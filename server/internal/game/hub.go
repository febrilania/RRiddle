// Package game holds the Resonance Riddle game rules: public matchmaking
// lobbies (one per question category) that fill empty seats with bots when
// nobody else shows up, private rooms joined by code, and timed trivia
// matches. Everything is in memory and guarded by one mutex; time only moves
// forward when Tick (or any public method) is called, which keeps the rules
// deterministic and easy to test with a fake clock.
package game

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	mrand "math/rand/v2"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
)

type Category = riddlev1.Category

const (
	CategoryGeneral  = riddlev1.Category_CATEGORY_GENERAL
	CategoryIT       = riddlev1.Category_CATEGORY_IT
	CategoryFootball = riddlev1.Category_CATEGORY_FOOTBALL
)

type Config struct {
	LobbyCapacity     int
	LobbyWait         time.Duration // how long to wait for humans before bots fill in
	StartDelay        time.Duration // countdown before question 1
	QuestionTime      time.Duration
	RevealTime        time.Duration
	QuestionsPerMatch int
	RoomMinPlayers    int
	RoomMaxPlayers    int
	// A human who has not called the server for this long is treated as gone.
	IdleTimeout time.Duration
	// Finished matches are forgotten after this long.
	FinishedTTL time.Duration
	Questions   []Question
	Now         func() time.Time
	Rand        *mrand.Rand
}

func DefaultConfig() Config {
	return Config{
		LobbyCapacity:     5,
		LobbyWait:         15 * time.Second,
		StartDelay:        3 * time.Second,
		QuestionTime:      15 * time.Second,
		RevealTime:        3 * time.Second,
		QuestionsPerMatch: 10,
		RoomMinPlayers:    2,
		RoomMaxPlayers:    20,
		IdleTimeout:       20 * time.Second,
		FinishedTTL:       5 * time.Minute,
		Questions:         QuestionBank,
		Now:               time.Now,
		Rand:              mrand.New(mrand.NewPCG(uint64(time.Now().UnixNano()), 0x5eed)),
	}
}

var (
	ErrInvalidProfile   = errors.New("name and player id are required")
	ErrNotInMatch       = errors.New("player is not in this match")
	ErrRoomNotFound     = errors.New("room tidak ditemukan")
	ErrRoomFull         = errors.New("room sudah penuh")
	ErrNotInRoom        = errors.New("kamu tidak ada di room")
	ErrNotHost          = errors.New("hanya host yang bisa memulai")
	ErrNotEnoughPlayers = errors.New("butuh minimal 2 pemain")
)

type Profile struct {
	PlayerID string
	Name     string
	AvatarID int32
}

type Phase int

const (
	PhaseStarting Phase = iota + 1
	PhaseQuestion
	PhaseReveal
	PhaseFinished
)

type player struct {
	id       string
	name     string
	avatarID int32
	bot      bool
	skill    float64 // bots only: chance of answering correctly
	score    int32
	left     bool
	lastSeen time.Time
	answers  map[int]answer
}

type answer struct {
	choice int32
	points int32
}

type botPlan struct {
	at     time.Time
	choice int32
}

type lobby struct {
	players  []*player
	deadline time.Time
}

type room struct {
	code     string
	hostID   string
	category Category
	players  []*player
	match    *match // last match started from this room
}

// host is the creator while they are in the room, else whoever joined first.
func (r *room) host() string {
	for _, p := range r.players {
		if p.id == r.hostID {
			return p.id
		}
	}
	if len(r.players) > 0 {
		return r.players[0].id
	}
	return ""
}

type match struct {
	id         string
	category   Category
	roomCode   string
	players    []*player
	questions  []Question // choices already shuffled for this match
	phase      Phase
	qIndex     int
	phaseStart time.Time
	phaseEnds  time.Time
	botPlans   map[string]botPlan
	finishedAt time.Time
}

type Hub struct {
	mu       sync.Mutex
	cfg      Config
	lobbies  map[Category]*lobby
	rooms    map[string]*room
	inRoom   map[string]*room
	matches  map[string]*match
	byPlayer map[string]*match
}

func NewHub(cfg Config) *Hub {
	return &Hub{
		cfg:      cfg,
		lobbies:  map[Category]*lobby{},
		rooms:    map[string]*room{},
		inRoom:   map[string]*room{},
		matches:  map[string]*match{},
		byPlayer: map[string]*match{},
	}
}

func normCategory(c Category) Category {
	switch c {
	case CategoryIT, CategoryFootball:
		return c
	}
	return CategoryGeneral
}

// enter validates the profile and handles a player who is already busy: it
// returns their state if they are in a running match (ok=false), and
// otherwise forgets any finished match.
func (h *Hub) enter(p *Profile, now time.Time) (State, bool, error) {
	p.Name = cleanName(p.Name)
	if p.PlayerID == "" || p.Name == "" {
		return nil, false, ErrInvalidProfile
	}
	h.tick(now)
	if m := h.byPlayer[p.PlayerID]; m != nil {
		me := m.player(p.PlayerID)
		if m.phase != PhaseFinished && !me.left {
			me.lastSeen = now
			return h.state(p.PlayerID, now), false, nil
		}
		delete(h.byPlayer, p.PlayerID)
	}
	return nil, true, nil
}

// Join puts the player in the public lobby for a category, unless they are
// already in a running match, in which case it only returns their state.
func (h *Hub) Join(p Profile, cat Category) (State, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	st, ok, err := h.enter(&p, now)
	if !ok {
		return st, err
	}
	cat = normCategory(cat)
	l := h.lobby(cat)
	for _, lp := range l.players {
		if lp.id == p.PlayerID {
			lp.name, lp.avatarID, lp.lastSeen = p.Name, p.AvatarID, now
			return h.state(p.PlayerID, now), nil
		}
	}
	h.leaveWaiting(p.PlayerID)
	if len(l.players) == 0 {
		l.deadline = now.Add(h.cfg.LobbyWait)
	}
	l.players = append(l.players, newPlayer(p, now))
	if len(l.players) >= h.cfg.LobbyCapacity {
		h.startPublic(cat, now)
	}
	return h.state(p.PlayerID, now), nil
}

// CreateRoom opens a private room with the player as host.
func (h *Hub) CreateRoom(p Profile, cat Category) (State, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	st, ok, err := h.enter(&p, now)
	if !ok {
		return st, err
	}
	h.leaveWaiting(p.PlayerID)
	r := &room{code: h.newRoomCode(), hostID: p.PlayerID, category: normCategory(cat)}
	r.players = []*player{newPlayer(p, now)}
	h.rooms[r.code] = r
	h.inRoom[p.PlayerID] = r
	return h.state(p.PlayerID, now), nil
}

// JoinRoom enters a private room by code. It is also how players go back to
// their room after a match.
func (h *Hub) JoinRoom(p Profile, code string) (State, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	st, ok, err := h.enter(&p, now)
	if !ok {
		return st, err
	}
	r := h.rooms[strings.ToUpper(strings.TrimSpace(code))]
	if r == nil {
		return nil, ErrRoomNotFound
	}
	if h.inRoom[p.PlayerID] == r {
		me := findPlayer(r.players, p.PlayerID)
		me.name, me.avatarID, me.lastSeen = p.Name, p.AvatarID, now
		return h.state(p.PlayerID, now), nil
	}
	if len(r.players) >= h.cfg.RoomMaxPlayers {
		return nil, ErrRoomFull
	}
	h.leaveWaiting(p.PlayerID)
	r.players = append(r.players, newPlayer(p, now))
	h.inRoom[p.PlayerID] = r
	return h.state(p.PlayerID, now), nil
}

// StartRoom starts a match for everyone waiting in the host's room.
func (h *Hub) StartRoom(playerID string) (State, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	h.touch(playerID, now)
	h.tick(now)
	r := h.inRoom[playerID]
	if r == nil {
		return nil, ErrNotInRoom
	}
	if r.host() != playerID {
		return nil, ErrNotHost
	}
	if len(r.players) < h.cfg.RoomMinPlayers {
		return nil, ErrNotEnoughPlayers
	}
	players := make([]*player, len(r.players))
	for i, rp := range r.players {
		players[i] = &player{id: rp.id, name: rp.name, avatarID: rp.avatarID, lastSeen: rp.lastSeen}
		delete(h.inRoom, rp.id)
	}
	r.players = nil
	r.match = h.startMatch(players, r.category, r.code, now)
	return h.state(playerID, now), nil
}

// Leave removes the player from their lobby or room, or marks them as gone
// from their match.
func (h *Hub) Leave(playerID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	h.tick(now)
	h.leaveWaiting(playerID)
	if m := h.byPlayer[playerID]; m != nil {
		if m.phase == PhaseFinished {
			delete(h.byPlayer, playerID)
		} else {
			m.player(playerID).left = true
			h.advance(m, now)
		}
	}
}

func (h *Hub) State(playerID string) State {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	h.touch(playerID, now)
	h.tick(now)
	return h.state(playerID, now)
}

// Answer records the player's first answer to the current question.
func (h *Hub) Answer(playerID, matchID string, questionIndex int, choice int32) (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.cfg.Now()
	h.touch(playerID, now)
	h.tick(now)
	m := h.byPlayer[playerID]
	if m == nil || m.id != matchID {
		return false, ErrNotInMatch
	}
	if m.phase != PhaseQuestion || m.qIndex != questionIndex {
		return false, nil
	}
	q := m.questions[m.qIndex]
	if choice < 0 || int(choice) >= len(q.Choices) {
		return false, nil
	}
	me := m.player(playerID)
	if me.left {
		return false, nil
	}
	if _, done := me.answers[m.qIndex]; done {
		return false, nil
	}
	h.record(m, me, choice, now)
	h.advance(m, now)
	return true, nil
}

// Tick moves lobbies and matches forward in time. Call it periodically so
// bots answer and phases change even when nobody is polling.
func (h *Hub) Tick() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.tick(h.cfg.Now())
}

func (h *Hub) tick(now time.Time) {
	// Drop humans who closed the app while waiting.
	for cat, l := range h.lobbies {
		l.players = h.dropIdle(l.players, now)
		if len(l.players) > 0 && !now.Before(l.deadline) {
			h.startPublic(cat, now)
		}
	}
	for code, r := range h.rooms {
		r.players = h.dropIdle(r.players, now)
		if len(r.players) == 0 && (r.match == nil || h.matches[r.match.id] == nil) {
			delete(h.rooms, code)
		}
	}
	for id, m := range h.matches {
		h.advance(m, now)
		if m.phase == PhaseFinished && now.Sub(m.finishedAt) > h.cfg.FinishedTTL {
			for _, p := range m.players {
				if h.byPlayer[p.id] == m {
					delete(h.byPlayer, p.id)
				}
			}
			delete(h.matches, id)
		}
	}
}

func (h *Hub) dropIdle(ps []*player, now time.Time) []*player {
	kept := ps[:0]
	for _, p := range ps {
		if now.Sub(p.lastSeen) <= h.cfg.IdleTimeout {
			kept = append(kept, p)
		} else {
			delete(h.inRoom, p.id)
		}
	}
	return kept
}

func (h *Hub) touch(playerID string, now time.Time) {
	for _, l := range h.lobbies {
		if p := findPlayer(l.players, playerID); p != nil {
			p.lastSeen = now
		}
	}
	if r := h.inRoom[playerID]; r != nil {
		findPlayer(r.players, playerID).lastSeen = now
	}
	if m := h.byPlayer[playerID]; m != nil {
		m.player(playerID).lastSeen = now
	}
}

func (h *Hub) lobby(cat Category) *lobby {
	l := h.lobbies[cat]
	if l == nil {
		l = &lobby{}
		h.lobbies[cat] = l
	}
	return l
}

// leaveWaiting takes the player out of any public lobby or private room.
func (h *Hub) leaveWaiting(playerID string) {
	for _, l := range h.lobbies {
		l.players = without(l.players, playerID)
	}
	if r := h.inRoom[playerID]; r != nil {
		r.players = without(r.players, playerID)
		delete(h.inRoom, playerID)
		if len(r.players) == 0 && (r.match == nil || r.match.phase == PhaseFinished) {
			delete(h.rooms, r.code)
		}
	}
}

func (h *Hub) startPublic(cat Category, now time.Time) {
	l := h.lobby(cat)
	players := l.players
	if len(players) > h.cfg.LobbyCapacity {
		players, l.players = players[:h.cfg.LobbyCapacity], players[h.cfg.LobbyCapacity:]
		l.deadline = now.Add(h.cfg.LobbyWait)
	} else {
		l.players = nil
	}
	players = append(players, h.makeBots(h.cfg.LobbyCapacity-len(players), players)...)
	h.startMatch(players, cat, "", now)
}

func (h *Hub) startMatch(players []*player, cat Category, roomCode string, now time.Time) *match {
	m := &match{
		id:         newID(),
		category:   cat,
		roomCode:   roomCode,
		players:    players,
		questions:  h.pickQuestions(cat),
		phase:      PhaseStarting,
		phaseStart: now,
		phaseEnds:  now.Add(h.cfg.StartDelay),
	}
	for _, p := range players {
		p.answers = map[int]answer{}
		if !p.bot {
			h.byPlayer[p.id] = m
		}
	}
	h.matches[m.id] = m
	return m
}

func (h *Hub) makeBots(n int, taken []*player) []*player {
	used := map[string]bool{}
	for _, p := range taken {
		used[strings.ToLower(p.name)] = true
	}
	names := append([]string(nil), BotNames...)
	h.cfg.Rand.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	bots := make([]*player, 0, n)
	for _, name := range names {
		if len(bots) == n {
			break
		}
		if used[strings.ToLower(name)] {
			continue
		}
		bots = append(bots, &player{
			id:       "bot-" + newID(),
			name:     name,
			avatarID: int32(h.cfg.Rand.IntN(AvatarCount)),
			bot:      true,
			skill:    0.45 + h.cfg.Rand.Float64()*0.35,
		})
	}
	return bots
}

func (h *Hub) pickQuestions(cat Category) []Question {
	var pool []Question
	for _, q := range h.cfg.Questions {
		if q.Pack == cat {
			pool = append(pool, q)
		}
	}
	if len(pool) == 0 {
		pool = h.cfg.Questions
	}
	idx := h.cfg.Rand.Perm(len(pool))
	n := min(h.cfg.QuestionsPerMatch, len(idx))
	out := make([]Question, n)
	for i := range n {
		q := pool[idx[i]]
		order := h.cfg.Rand.Perm(len(q.Choices))
		shuffled := Question{Text: q.Text, Category: q.Category, Pack: q.Pack, Choices: make([]string, len(q.Choices))}
		for to, from := range order {
			shuffled.Choices[to] = q.Choices[from]
			if from == q.Answer {
				shuffled.Answer = to
			}
		}
		out[i] = shuffled
	}
	return out
}

// advance applies every phase change that is due by now. Phase boundaries are
// chained from the previous boundary, not from now, so a late tick does not
// stretch the game.
func (h *Hub) advance(m *match, now time.Time) {
	for {
		if m.phase != PhaseFinished {
			h.idleOut(m, now)
			if !h.activeHumansLeft(m) {
				h.finish(m, now)
			}
		}
		switch m.phase {
		case PhaseFinished:
			return
		case PhaseStarting:
			if now.Before(m.phaseEnds) {
				return
			}
			h.startQuestion(m, 0, m.phaseEnds)
		case PhaseQuestion:
			h.runBots(m, now)
			if now.Before(m.phaseEnds) && !h.everyoneAnswered(m) {
				return
			}
			at := m.phaseEnds
			if now.Before(at) {
				at = now
			}
			m.phase, m.phaseStart, m.phaseEnds = PhaseReveal, at, at.Add(h.cfg.RevealTime)
		case PhaseReveal:
			if now.Before(m.phaseEnds) {
				return
			}
			if m.qIndex+1 >= len(m.questions) {
				h.finish(m, m.phaseEnds)
				return
			}
			h.startQuestion(m, m.qIndex+1, m.phaseEnds)
		}
	}
}

func (h *Hub) startQuestion(m *match, i int, at time.Time) {
	m.phase, m.qIndex, m.phaseStart, m.phaseEnds = PhaseQuestion, i, at, at.Add(h.cfg.QuestionTime)
	q := m.questions[i]
	m.botPlans = map[string]botPlan{}
	for _, p := range m.players {
		if !p.bot {
			continue
		}
		// Bots think for 15%–80% of the time limit, longer on the ones they miss.
		frac := 0.15 + h.cfg.Rand.Float64()*0.5
		choice := int32(q.Answer)
		if h.cfg.Rand.Float64() > p.skill {
			frac += 0.15
			choice = int32((q.Answer + 1 + h.cfg.Rand.IntN(len(q.Choices)-1)) % len(q.Choices))
		}
		m.botPlans[p.id] = botPlan{at: at.Add(time.Duration(frac * float64(h.cfg.QuestionTime))), choice: choice}
	}
}

func (h *Hub) runBots(m *match, now time.Time) {
	for _, p := range m.players {
		plan, ok := m.botPlans[p.id]
		if !ok || now.Before(plan.at) {
			continue
		}
		if _, done := p.answers[m.qIndex]; !done && plan.at.Before(m.phaseEnds) {
			h.record(m, p, plan.choice, plan.at)
		}
		delete(m.botPlans, p.id)
	}
}

func (h *Hub) idleOut(m *match, now time.Time) {
	for _, p := range m.players {
		if !p.bot && !p.left && now.Sub(p.lastSeen) > h.cfg.IdleTimeout {
			p.left = true
		}
	}
}

// record scores an answer: 100 for a correct one plus up to 100 for speed.
func (h *Hub) record(m *match, p *player, choice int32, at time.Time) {
	var pts int32
	if int(choice) == m.questions[m.qIndex].Answer {
		left := m.phaseEnds.Sub(at)
		pts = 100 + int32(100*left/h.cfg.QuestionTime)
	}
	p.answers[m.qIndex] = answer{choice: choice, points: pts}
	p.score += pts
}

func (h *Hub) everyoneAnswered(m *match) bool {
	for _, p := range m.players {
		if p.left {
			continue
		}
		if _, ok := p.answers[m.qIndex]; !ok {
			return false
		}
	}
	return true
}

func (h *Hub) activeHumansLeft(m *match) bool {
	for _, p := range m.players {
		if !p.bot && !p.left {
			return true
		}
	}
	return false
}

func (h *Hub) finish(m *match, at time.Time) {
	m.phase, m.phaseStart, m.phaseEnds, m.finishedAt = PhaseFinished, at, at, at
	m.botPlans = nil
}

func (m *match) player(id string) *player { return findPlayer(m.players, id) }

func findPlayer(ps []*player, id string) *player {
	for _, p := range ps {
		if p.id == id {
			return p
		}
	}
	return nil
}

func without(ps []*player, id string) []*player {
	kept := ps[:0]
	for _, p := range ps {
		if p.id != id {
			kept = append(kept, p)
		}
	}
	return kept
}

func newPlayer(p Profile, now time.Time) *player {
	return &player{id: p.PlayerID, name: p.Name, avatarID: p.AvatarID, lastSeen: now}
}

// ranks returns 1-based ranks; equal scores share a rank.
func (m *match) ranks() map[string]int32 {
	sorted := append([]*player(nil), m.players...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].score > sorted[j].score })
	out := map[string]int32{}
	for i, p := range sorted {
		if i > 0 && p.score == sorted[i-1].score {
			out[p.id] = out[sorted[i-1].id]
		} else {
			out[p.id] = int32(i + 1)
		}
	}
	return out
}

// Reward is the diamonds a player earns for finishing at a rank.
func Reward(rank int32) int32 {
	switch rank {
	case 1:
		return 50
	case 2:
		return 30
	case 3:
		return 20
	default:
		return 10
	}
}

func cleanName(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 16 {
		s = string([]rune(s)[:16])
	}
	return s
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Room codes skip look-alike characters (0/O, 1/I/L).
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func (h *Hub) newRoomCode() string {
	for {
		b := make([]byte, 5)
		for i := range b {
			b[i] = codeAlphabet[h.cfg.Rand.IntN(len(codeAlphabet))]
		}
		if code := string(b); h.rooms[code] == nil {
			return code
		}
	}
}
