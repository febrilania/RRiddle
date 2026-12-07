package game

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"connectrpc.com/connect"

	riddlev1 "github.com/febrilania/RRiddle/server/gen/riddle/v1"
	"github.com/febrilania/RRiddle/server/gen/riddle/v1/riddlev1connect"
)

// Exercises the service over real gRPC (HTTP/2), gRPC-Web and Connect.
func TestServiceOverAllProtocols(t *testing.T) {
	h, c := newTestHub(t)
	mux := http.NewServeMux()
	mux.Handle(riddlev1connect.NewGameServiceHandler(&Service{Hub: h, WatchInterval: 10 * time.Millisecond}))
	srv := httptest.NewUnstartedServer(mux)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	ctx := context.Background()
	clients := map[string]riddlev1connect.GameServiceClient{
		"grpc":    riddlev1connect.NewGameServiceClient(srv.Client(), srv.URL, connect.WithGRPC()),
		"grpcweb": riddlev1connect.NewGameServiceClient(srv.Client(), srv.URL, connect.WithGRPCWeb()),
		"connect": riddlev1connect.NewGameServiceClient(srv.Client(), srv.URL),
	}
	for name, cl := range clients {
		res, err := cl.JoinQueue(ctx, connect.NewRequest(&riddlev1.JoinQueueRequest{
			Profile: &riddlev1.Profile{PlayerId: name, Name: name, AvatarId: 3},
		}))
		if err != nil {
			t.Fatalf("%s: join: %v", name, err)
		}
		if res.Msg.State.GetStatus() != riddlev1.Status_STATUS_SEARCHING {
			t.Fatalf("%s: want searching, got %v", name, res.Msg.State.GetStatus())
		}
	}

	_, err := clients["grpc"].JoinQueue(ctx, connect.NewRequest(&riddlev1.JoinQueueRequest{Profile: &riddlev1.Profile{}}))
	if connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("want InvalidArgument, got %v", err)
	}

	c.add(16 * time.Second)
	sctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	stream, err := clients["grpc"].WatchState(sctx, connect.NewRequest(&riddlev1.GetStateRequest{PlayerId: "grpc"}))
	if err != nil {
		t.Fatal(err)
	}
	if !stream.Receive() {
		t.Fatalf("stream: %v", stream.Err())
	}
	st := stream.Msg()
	if st.Status != riddlev1.Status_STATUS_PLAYING || len(st.Match.Players) != 5 {
		t.Fatalf("want playing with 5, got %v", st)
	}
	cancel()

	c.add(3 * time.Second)
	ans, err := clients["connect"].SubmitAnswer(ctx, connect.NewRequest(&riddlev1.SubmitAnswerRequest{
		PlayerId: "connect", MatchId: st.Match.Id, QuestionIndex: 0, ChoiceIndex: 1,
	}))
	if err != nil || !ans.Msg.Accepted {
		t.Fatalf("answer: %v %v", ans, err)
	}
	_, err = clients["grpc"].SubmitAnswer(ctx, connect.NewRequest(&riddlev1.SubmitAnswerRequest{PlayerId: "grpc", MatchId: "nope"}))
	if connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("want FailedPrecondition, got %v", err)
	}
}
