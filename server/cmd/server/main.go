// Command server runs the Resonance Riddle game server.
//
// It serves riddle.v1.GameService over gRPC, gRPC-Web and the Connect
// protocol on one port (HTTP/1.1 and cleartext HTTP/2).
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	connectcors "connectrpc.com/cors"
	"connectrpc.com/grpcreflect"
	"github.com/rs/cors"

	"github.com/febrilania/RRiddle/server/gen/riddle/v1/riddlev1connect"
	"github.com/febrilania/RRiddle/server/internal/game"
)

func main() {
	addr := ":" + envOr("PORT", "8080")
	cfg := game.DefaultConfig()
	if d, err := time.ParseDuration(os.Getenv("LOBBY_WAIT")); err == nil {
		cfg.LobbyWait = d
	}
	hub := game.NewHub(cfg)

	mux := http.NewServeMux()
	mux.Handle(riddlev1connect.NewGameServiceHandler(&game.Service{Hub: hub}))
	reflector := grpcreflect.NewStaticReflector(riddlev1connect.GameServiceName)
	mux.Handle(grpcreflect.NewHandlerV1(reflector))
	mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("Resonance Riddle game server is running.\n"))
	})

	// The Expo web build runs on another origin; native apps ignore CORS.
	origins := []string{"*"}
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		origins = strings.Split(v, ",")
	}
	handler := cors.New(cors.Options{
		AllowedOrigins: origins,
		AllowedMethods: connectcors.AllowedMethods(),
		AllowedHeaders: connectcors.AllowedHeaders(),
		ExposedHeaders: connectcors.ExposedHeaders(),
		MaxAge:         7200,
	}).Handler(mux)

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true) // native gRPC without TLS
	srv := &http.Server{Addr: addr, Handler: handler, Protocols: protocols, ReadHeaderTimeout: 10 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		t := time.NewTicker(200 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				hub.Tick()
			}
		}
	}()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()

	log.Printf("Resonance Riddle server listening on %s (lobby wait %s)", addr, cfg.LobbyWait)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
