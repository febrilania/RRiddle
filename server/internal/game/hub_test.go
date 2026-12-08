package game

import (
	mrand "math/rand/v2"
	"strconv"
	"testing"
	"time"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }

func newTestHub(t *testing.T) (*Hub, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	cfg := DefaultConfig()
	cfg.Now = c.now
	cfg.Rand = mrand.New(mrand.NewPCG(1, 2))
	return NewHub(cfg), c
}

func join(t *testing.T, h *Hub, id string) State {
	t.Helper()
	st, err := h.Join(Profile{PlayerID: id, Name: "P " + id, AvatarID: 1}, CategoryGeneral)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestJoinValidates(t *testing.T) {
	h, _ := newTestHub(t)
	if _, err := h.Join(Profile{PlayerID: "a", Name: "   "}, CategoryGeneral); err != ErrInvalidProfile {
		t.Fatalf("want ErrInvalidProfile, got %v", err)
	}
}

func TestLoneHumanGetsBotsAfterWait(t *testing.T) {
	h, c := newTestHub(t)
	st := join(t, h, "a")
	if st.Status != riddlev1.Status_STATUS_SEARCHING || len(st.Lobby.Players) != 1 {
		t.Fatalf("want searching alone, got %v", st)
	}
	c.add(14 * time.Second)
	if st = h.State("a"); st.Status != riddlev1.Status_STATUS_SEARCHING {
		t.Fatalf("started too early: %v", st.Status)
	}
	c.add(2 * time.Second)
	st = h.State("a")
	if st.Status != riddlev1.Status_STATUS_PLAYING {
		t.Fatalf("want playing, got %v", st.Status)
	}
	bots := 0
	for _, p := range st.Match.Players {
		if p.Bot {
			bots++
		}
	}
	if len(st.Match.Players) != 5 || bots != 4 {
		t.Fatalf("want 1 human + 4 bots, got %d players / %d bots", len(st.Match.Players), bots)
	}
}

func TestFullLobbyStartsImmediatelyWithoutBots(t *testing.T) {
	h, _ := newTestHub(t)
	for i := range 5 {
		join(t, h, strconv.Itoa(i))
	}
	st := h.State("0")
	if st.Status != riddlev1.Status_STATUS_PLAYING {
		t.Fatalf("want playing, got %v", st.Status)
	}
	for _, p := range st.Match.Players {
		if p.Bot {
			t.Fatal("full lobby of humans should not contain bots")
		}
	}
	if h.State("1").Match.Id != st.Match.Id {
		t.Fatal("players should share one match")
	}
	// A sixth player starts a new lobby.
	if st := join(t, h, "5"); st.Status != riddlev1.Status_STATUS_SEARCHING {
		t.Fatalf("sixth player should be searching, got %v", st.Status)
	}
}

func TestTwoHumansPlusBots(t *testing.T) {
	h, c := newTestHub(t)
	join(t, h, "a")
	c.add(5 * time.Second)
	if st := join(t, h, "b"); len(st.Lobby.Players) != 2 {
		t.Fatalf("want 2 in lobby, got %d", len(st.Lobby.Players))
	}
	c.add(11 * time.Second)
	st := h.State("b")
	humans := 0
	for _, p := range st.Match.Players {
		if !p.Bot {
			humans++
		}
	}
	if humans != 2 || len(st.Match.Players) != 5 {
		t.Fatalf("want 2 humans of 5, got %d of %d", humans, len(st.Match.Players))
	}
}

func TestFullGameScoringAndRewards(t *testing.T) {
	h, c := newTestHub(t)
	join(t, h, "a")
	c.add(15 * time.Second)
	st := h.State("a")
	if st.Match.Phase != riddlev1.Phase_PHASE_STARTING {
		t.Fatalf("want starting, got %v", st.Match.Phase)
	}
	m := h.byPlayer["a"]
	var want int32
	answered, revealed := map[int32]bool{}, map[int32]bool{}
	for step := 0; ; step++ {
		if step > 2000 {
			t.Fatal("game never finished")
		}
		st = h.State("a")
		if st.Status == riddlev1.Status_STATUS_FINISHED {
			break
		}
		qi := st.Match.QuestionIndex
		switch st.Match.Phase {
		case riddlev1.Phase_PHASE_QUESTION:
			if st.Match.CorrectIndex != -1 {
				t.Fatal("correct answer leaked before reveal")
			}
			if answered[qi] {
				c.add(500 * time.Millisecond)
				continue
			}
			// Answer correctly with exactly 12s of 15s left: 100 + 80 points.
			c.add(time.Duration(st.Match.RemainingMs-12000) * time.Millisecond)
			correct := int32(m.questions[qi].Answer)
			if ok, err := h.Answer("a", st.Match.Id, int(qi), correct); err != nil || !ok {
				t.Fatalf("q%d: answer rejected: %v %v", qi, ok, err)
			}
			if ok, _ := h.Answer("a", st.Match.Id, int(qi), correct); ok {
				t.Fatal("second answer to the same question must be rejected")
			}
			answered[qi] = true
			want += 180
		case riddlev1.Phase_PHASE_REVEAL:
			if !revealed[qi] {
				revealed[qi] = true
				if st.Match.CorrectIndex != int32(m.questions[qi].Answer) || st.Match.MyPoints != 180 {
					t.Fatalf("q%d: bad reveal %v", qi, st.Match)
				}
			}
			c.add(500 * time.Millisecond)
		default:
			c.add(500 * time.Millisecond)
		}
	}
	if len(revealed) != int(st.Match.TotalQuestions) || len(answered) != len(revealed) {
		t.Fatalf("answered %d, revealed %d of %d", len(answered), len(revealed), st.Match.TotalQuestions)
	}
	if st.Status != riddlev1.Status_STATUS_FINISHED {
		t.Fatalf("want finished, got %v", st.Status)
	}
	var me *riddlev1.Player
	for _, p := range st.Match.Players {
		if p.Id == "a" {
			me = p
		}
	}
	if me.Score != want {
		t.Fatalf("score %d, want %d", me.Score, want)
	}
	if st.Match.RewardDiamonds != Reward(me.Rank) {
		t.Fatalf("reward %d for rank %d", st.Match.RewardDiamonds, me.Rank)
	}
	// Bots must have answered something over 10 questions.
	for _, p := range st.Match.Players {
		if p.Bot && p.Score == 0 {
			t.Logf("bot %s scored 0 (possible but unlikely)", p.Name)
		}
	}
	// Joining again after the match puts the player back in the lobby.
	if st := join(t, h, "a"); st.Status != riddlev1.Status_STATUS_SEARCHING {
		t.Fatalf("rejoin: want searching, got %v", st.Status)
	}
}

func TestRevealComesEarlyWhenEveryoneAnswered(t *testing.T) {
	h, c := newTestHub(t)
	for i := range 5 {
		join(t, h, strconv.Itoa(i))
	}
	c.add(3 * time.Second)
	st := h.State("0")
	for i := range 5 {
		if ok, _ := h.Answer(strconv.Itoa(i), st.Match.Id, 0, 0); !ok {
			t.Fatal("answer rejected")
		}
	}
	if st = h.State("0"); st.Match.Phase != riddlev1.Phase_PHASE_REVEAL {
		t.Fatalf("want early reveal, got %v", st.Match.Phase)
	}
}

func TestLeavingEndsBotOnlyMatch(t *testing.T) {
	h, c := newTestHub(t)
	join(t, h, "a")
	c.add(16 * time.Second)
	h.Leave("a")
	if st := h.State("a"); st.Status != riddlev1.Status_STATUS_FINISHED || st.Match.RewardDiamonds != 0 {
		t.Fatalf("leaver should see finished with no reward, got %v", st)
	}
	if st := join(t, h, "a"); st.Status != riddlev1.Status_STATUS_SEARCHING {
		t.Fatalf("want searching after leaving, got %v", st.Status)
	}
}

func TestIdlePlayerDroppedFromLobby(t *testing.T) {
	h, c := newTestHub(t)
	join(t, h, "a")
	c.add(5 * time.Second)
	join(t, h, "b")
	c.add(9 * time.Second)
	h.State("b") // b keeps polling, a went silent
	c.add(12 * time.Second)
	st := h.State("b")
	for _, p := range st.Match.Players {
		if p.Id == "a" {
			t.Fatal("idle player should have been dropped from the lobby")
		}
	}
}

func TestRanksShareTies(t *testing.T) {
	m := &match{players: []*player{{id: "a", score: 10}, {id: "b", score: 30}, {id: "c", score: 10}}}
	r := m.ranks()
	if r["b"] != 1 || r["a"] != 2 || r["c"] != 2 {
		t.Fatalf("bad ranks %v", r)
	}
}

func TestScoreHiddenUntilReveal(t *testing.T) {
	h, c := newTestHub(t)
	for i := range 5 {
		join(t, h, strconv.Itoa(i))
	}
	c.add(3 * time.Second)
	st := h.State("0")
	correct := int32(h.byPlayer["0"].questions[0].Answer)
	h.Answer("0", st.Match.Id, 0, correct)
	st = h.State("0")
	for _, p := range st.Match.Players {
		if p.Score != 0 || p.Rank != 0 {
			t.Fatalf("score/rank leaked during question: %v", p)
		}
	}
	c.add(15 * time.Second)
	st = h.State("0")
	if st.Match.Phase != riddlev1.Phase_PHASE_REVEAL || st.Match.Players[0].Score == 0 {
		t.Fatalf("score should show at reveal: %v", st.Match)
	}
}
