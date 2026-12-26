package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/activity-tracker/internal/app/config"
	"github.com/activity-tracker/internal/app/monitor"
)

type Server struct {
	host    string
	port    string
	timeout time.Duration
}

func (s *Server) Start(ctx context.Context, m *monitor.Monitor) error {
	fmt.Println("Starting http server...")

	// API routes
	http.HandleFunc("POST /api/v1/tracker", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Action string `json:"action"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}

		switch req.Action {
		case "pause":
			m.Pause()
			w.Write([]byte("Action accepted: " + req.Action))
		case "resume":
			m.Resume()
			w.Write([]byte("Action accepted: " + req.Action))
		default:
			http.Error(w, "invalid action", http.StatusBadRequest)
		}
	})

	// Leaving Handler nil tells http.Server to use http.DefaultServeMux
	srv := &http.Server{
		Addr:        s.host + ":" + s.port,
		ReadTimeout: s.timeout,
	}

	go func() {
		<-ctx.Done()
		fmt.Println("Shutting down the server...")
		srv.Shutdown(context.Background())
		fmt.Println("Shutting down the server...[OK]")
	}()

	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		return err
	}

	fmt.Println("Starting http server...[OK]")
	return nil
}

// Factory method for server creation
func StartNewHttpServer(config config.ServerConfig, ctx context.Context, m *monitor.Monitor) {
	server := &Server{
		host:    config.Host,
		port:    config.Port,
		timeout: config.Timeout,
	}
	go server.Start(ctx, m)
}
