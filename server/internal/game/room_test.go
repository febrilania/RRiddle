package game

import (
	"testing"
	"time"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
)

func prof(id string) Profile { return Profile{PlayerID: id, Name: "P " + id, AvatarID: 2} }

func TestCategoriesHaveOwnLobbiesAndQuestions(t *testing.T) {
	h, c := newTestHub(t)
	if _, err := h.Join(prof("a"), CategoryIT); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Join(prof("b"), CategoryFootball); err != nil {
		t.Fatal(err)
	}
	if st := h.State("a"); len(st.Lobby.Players) != 1 || st.Lobby.Category != CategoryIT {
		t.Fatalf("IT lobby should hold only a: %v", st.Lobby)
	}
	c.add(16 * time.Second)
	for id, want := range map[string]Category{"a": CategoryIT, "b": CategoryFootball} {
		st := h.State(id)
		if st.Status != riddlev1.Status_STATUS_PLAYING || st.Match.Category != want {
			t.Fatalf("%s: want playing %v, got %v", id, want, st)
		}
		m := h.byPlayer[id]
		for _, q := range m.questions {
			if q.Pack != want {
				t.Fatalf("%s: question from wrong pack: %+v", id, q)
			}
		}
	}
}

func TestPacksHaveEnoughQuestions(t *testing.T) {
	for _, cat := range []Category{CategoryGeneral, CategoryIT, CategoryFootball} {
		n := 0
		for _, q := range QuestionBank {
			if q.Pack == cat {
				n++
				if q.Answer != 0 || len(q.Choices) != 4 {
					t.Fatalf("bad question %+v", q)
				}
			}
		}
		if n < 20 {
			t.Fatalf("%v has only %d questions", cat, n)
		}
	}
}

func TestPrivateRoomFlow(t *testing.T) {
	h, c := newTestHub(t)
	st, err := h.CreateRoom(prof("host"), CategoryFootball)
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != riddlev1.Status_STATUS_IN_ROOM || st.Room.HostId != "host" || len(st.Room.Code) != 5 {
		t.Fatalf("bad room: %v", st)
	}
	code := st.Room.Code

	if _, err := h.StartRoom("host"); err != ErrNotEnoughPlayers {
		t.Fatalf("want ErrNotEnoughPlayers, got %v", err)
	}
	if _, err := h.JoinRoom(prof("x"), "ZZZZZ"); err != ErrRoomNotFound {
		t.Fatalf("want ErrRoomNotFound, got %v", err)
	}
	// Codes are case-insensitive.
	if st, err = h.JoinRoom(prof("g1"), " "+toLower(code)+" "); err != nil || len(st.Room.Players) != 2 {
		t.Fatalf("join: %v %v", st, err)
	}
	if _, err := h.StartRoom("g1"); err != ErrNotHost {
		t.Fatalf("want ErrNotHost, got %v", err)
	}
	// Waiting players do not time out of the room while they keep polling,
	// and the room never waits for a timer.
	for range 12 {
		c.add(5 * time.Second)
		h.State("host")
		if st := h.State("g1"); st.Status != riddlev1.Status_STATUS_IN_ROOM {
			t.Fatalf("g1 should still be in room: %v", st.Status)
		}
	}
	if _, err := h.JoinRoom(prof("g2"), code); err != nil {
		t.Fatal(err)
	}

	st, err = h.StartRoom("host")
	if err != nil {
		t.Fatal(err)
	}
	if st.Status != riddlev1.Status_STATUS_PLAYING || len(st.Match.Players) != 3 || st.Match.RoomCode != code {
		t.Fatalf("want 3-player room match, got %v", st)
	}
	for _, p := range st.Match.Players {
		if p.Bot {
			t.Fatal("private rooms have no bots")
		}
	}
	if st.Match.Category != CategoryFootball {
		t.Fatalf("wrong category %v", st.Match.Category)
	}

	// Play it out: everyone answers instantly.
	for i := 0; i < 200 && h.State("host").Status == riddlev1.Status_STATUS_PLAYING; i++ {
		for _, id := range []string{"host", "g1", "g2"} {
			s := h.State(id)
			if s.Match.Phase == riddlev1.Phase_PHASE_QUESTION {
				_, _ = h.Answer(id, s.Match.Id, int(s.Match.QuestionIndex), 0)
			}
		}
		c.add(time.Second)
	}
	if st := h.State("g1"); st.Status != riddlev1.Status_STATUS_FINISHED || st.Match.RewardDiamonds == 0 {
		t.Fatalf("want finished with reward, got %v", st)
	}

	// Back to the same room; the first one back is host until the creator returns.
	if st, err = h.JoinRoom(prof("g1"), code); err != nil || st.Room.HostId != "g1" {
		t.Fatalf("rejoin: %v %v", st, err)
	}
	if st, err = h.JoinRoom(prof("host"), code); err != nil || st.Room.HostId != "host" {
		t.Fatalf("creator should be host again: %v %v", st, err)
	}
	h.Leave("host")
	if st := h.State("g1"); st.Room.HostId != "g1" || len(st.Room.Players) != 1 {
		t.Fatalf("host left: %v", st.Room)
	}
	h.Leave("g1")
	if st := h.State("g2"); st.Status != riddlev1.Status_STATUS_FINISHED {
		t.Fatalf("g2 still sees results: %v", st.Status)
	}
	h.Leave("g2")
	h.Tick()
	if len(h.rooms) != 0 {
		t.Fatalf("empty room should be gone, have %d", len(h.rooms))
	}
}

func TestRoomDropsIdlePlayersAndIsCapped(t *testing.T) {
	h, c := newTestHub(t)
	h.cfg.RoomMaxPlayers = 3
	st, _ := h.CreateRoom(prof("a"), CategoryIT)
	code := st.Room.Code
	h.JoinRoom(prof("b"), code)
	h.JoinRoom(prof("c"), code)
	if _, err := h.JoinRoom(prof("d"), code); err != ErrRoomFull {
		t.Fatalf("want ErrRoomFull, got %v", err)
	}
	c.add(10 * time.Second)
	h.State("a")
	c.add(15 * time.Second) // b and c silent for 25s
	if st := h.State("a"); len(st.Room.Players) != 1 {
		t.Fatalf("idle players should be dropped: %v", st.Room.Players)
	}
	if st := h.State("b"); st.Status != riddlev1.Status_STATUS_IDLE {
		t.Fatalf("b should be idle, got %v", st.Status)
	}
}

func TestCreatingRoomLeavesPublicLobby(t *testing.T) {
	h, _ := newTestHub(t)
	h.Join(prof("a"), CategoryGeneral)
	st, _ := h.CreateRoom(prof("a"), CategoryGeneral)
	if st.Status != riddlev1.Status_STATUS_IN_ROOM || len(h.lobby(CategoryGeneral).players) != 0 {
		t.Fatalf("should have left the lobby: %v", st)
	}
	st, _ = h.Join(prof("a"), CategoryGeneral)
	if st.Status != riddlev1.Status_STATUS_SEARCHING || len(h.rooms) != 0 {
		t.Fatalf("should have left the room: %v rooms=%d", st, len(h.rooms))
	}
}

func toLower(s string) string {
	b := []byte(s)
	for i, ch := range b {
		if ch >= 'A' && ch <= 'Z' {
			b[i] = ch + 32
		}
	}
	return string(b)
}
