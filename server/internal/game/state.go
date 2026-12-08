package game

import (
	"time"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
)

// State is what one player's screen needs, in wire form.
type State = *riddlev1.GameState

func (h *Hub) state(playerID string, now time.Time) State {
	for cat, l := range h.lobbies {
		if findPlayer(l.players, playerID) != nil {
			lobby := &riddlev1.Lobby{
				Capacity:    int32(h.cfg.LobbyCapacity),
				RemainingMs: msUntil(now, l.deadline),
				Category:    cat,
			}
			for _, lp := range l.players {
				lobby.Players = append(lobby.Players, &riddlev1.Player{Id: lp.id, Name: lp.name, AvatarId: lp.avatarID})
			}
			return &riddlev1.GameState{Status: riddlev1.Status_STATUS_SEARCHING, Lobby: lobby}
		}
	}
	m := h.byPlayer[playerID]
	if m == nil {
		if r := h.inRoom[playerID]; r != nil {
			return h.roomState(r)
		}
		return &riddlev1.GameState{Status: riddlev1.Status_STATUS_IDLE}
	}

	ranks := m.ranks()
	out := &riddlev1.Match{
		Id:              m.id,
		Phase:           phaseToProto(m.phase),
		QuestionIndex:   int32(m.qIndex),
		TotalQuestions:  int32(len(m.questions)),
		RemainingMs:     msUntil(now, m.phaseEnds),
		PhaseDurationMs: int32(m.phaseEnds.Sub(m.phaseStart).Milliseconds()),
		CorrectIndex:    -1,
		MyChoice:        -1,
		Category:        m.category,
		RoomCode:        m.roomCode,
	}
	for _, p := range m.players {
		a, answered := p.answers[m.qIndex]
		score := p.score
		if answered && m.phase == PhaseQuestion {
			// Hide this question's points until the reveal, or the score
			// would give away whether an answer was right.
			score -= a.points
		}
		rank := ranks[p.id]
		if m.phase == PhaseQuestion {
			rank = 0 // would leak the same way
		}
		out.Players = append(out.Players, &riddlev1.Player{
			Id: p.id, Name: p.name, AvatarId: p.avatarID, Bot: p.bot,
			Score: score, Rank: rank, Left: p.left,
			Answered: answered && (m.phase == PhaseQuestion || m.phase == PhaseReveal),
		})
	}
	if m.phase == PhaseQuestion || m.phase == PhaseReveal {
		q := m.questions[m.qIndex]
		out.Question = &riddlev1.Question{Text: q.Text, Choices: q.Choices, Category: q.Category}
		if a, ok := m.player(playerID).answers[m.qIndex]; ok {
			out.MyChoice = a.choice
			if m.phase == PhaseReveal {
				out.MyPoints = a.points
			}
		}
		if m.phase == PhaseReveal {
			out.CorrectIndex = int32(q.Answer)
		}
	}
	status := riddlev1.Status_STATUS_PLAYING
	if m.phase == PhaseFinished {
		status = riddlev1.Status_STATUS_FINISHED
		if me := m.player(playerID); !me.left {
			out.RewardDiamonds = Reward(ranks[playerID])
		}
	}
	return &riddlev1.GameState{Status: status, Match: out}
}

func (h *Hub) roomState(r *room) State {
	out := &riddlev1.Room{
		Code: r.code, HostId: r.host(), Category: r.category,
		MinPlayers: int32(h.cfg.RoomMinPlayers), MaxPlayers: int32(h.cfg.RoomMaxPlayers),
	}
	for _, p := range r.players {
		out.Players = append(out.Players, &riddlev1.Player{Id: p.id, Name: p.name, AvatarId: p.avatarID})
	}
	return &riddlev1.GameState{Status: riddlev1.Status_STATUS_IN_ROOM, Room: out}
}

func phaseToProto(p Phase) riddlev1.Phase {
	switch p {
	case PhaseStarting:
		return riddlev1.Phase_PHASE_STARTING
	case PhaseQuestion:
		return riddlev1.Phase_PHASE_QUESTION
	case PhaseReveal:
		return riddlev1.Phase_PHASE_REVEAL
	case PhaseFinished:
		return riddlev1.Phase_PHASE_FINISHED
	}
	return riddlev1.Phase_PHASE_UNSPECIFIED
}

func msUntil(now, t time.Time) int32 {
	if d := t.Sub(now); d > 0 {
		return int32(d.Milliseconds())
	}
	return 0
}
