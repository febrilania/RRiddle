package game

import (
	"context"
	"errors"
	"time"

	"connectrpc.com/connect"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
	"github.com/febrilania/RRiddle/server/gen/riddle/v1/riddlev1connect"
)

// Service exposes the Hub as the riddle.v1.GameService gRPC/Connect service.
type Service struct {
	Hub *Hub
	// How often WatchState pushes a fresh snapshot.
	WatchInterval time.Duration
}

var _ riddlev1connect.GameServiceHandler = (*Service)(nil)

func (s *Service) JoinQueue(_ context.Context, req *connect.Request[riddlev1.JoinQueueRequest]) (*connect.Response[riddlev1.JoinQueueResponse], error) {
	p := req.Msg.GetProfile()
	st, err := s.Hub.Join(Profile{PlayerID: p.GetPlayerId(), Name: p.GetName(), AvatarID: p.GetAvatarId()})
	if errors.Is(err, ErrInvalidProfile) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&riddlev1.JoinQueueResponse{State: st}), nil
}

func (s *Service) LeaveQueue(_ context.Context, req *connect.Request[riddlev1.LeaveQueueRequest]) (*connect.Response[riddlev1.LeaveQueueResponse], error) {
	s.Hub.Leave(req.Msg.GetPlayerId())
	return connect.NewResponse(&riddlev1.LeaveQueueResponse{}), nil
}

func (s *Service) GetState(_ context.Context, req *connect.Request[riddlev1.GetStateRequest]) (*connect.Response[riddlev1.GameState], error) {
	return connect.NewResponse(s.Hub.State(req.Msg.GetPlayerId())), nil
}

func (s *Service) WatchState(ctx context.Context, req *connect.Request[riddlev1.GetStateRequest], stream *connect.ServerStream[riddlev1.GameState]) error {
	every := s.WatchInterval
	if every <= 0 {
		every = 250 * time.Millisecond
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if err := stream.Send(s.Hub.State(req.Msg.GetPlayerId())); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

func (s *Service) SubmitAnswer(_ context.Context, req *connect.Request[riddlev1.SubmitAnswerRequest]) (*connect.Response[riddlev1.SubmitAnswerResponse], error) {
	m := req.Msg
	ok, err := s.Hub.Answer(m.GetPlayerId(), m.GetMatchId(), int(m.GetQuestionIndex()), m.GetChoiceIndex())
	if errors.Is(err, ErrNotInMatch) {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&riddlev1.SubmitAnswerResponse{Accepted: ok}), nil
}
