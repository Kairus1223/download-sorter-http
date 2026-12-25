package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type statusSnapshot struct {
	Running           bool           `json:"running"`
	Runs              int            `json:"runs"`
	ScannedEntries    int            `json:"scanned_entries"`
	RecognizedFiles   int            `json:"recognized_files"`
	Processed         int            `json:"processed"`
	Planned           int            `json:"planned"`
	Skipped           int            `json:"skipped"`
	Errors            int            `json:"errors"`
	ByCategory        map[string]int `json:"by_category"`
	LastRunStartedAt  *time.Time     `json:"last_run_started_at,omitempty"`
	LastRunFinishedAt *time.Time     `json:"last_run_finished_at,omitempty"`
	LastRunError      string         `json:"last_run_error,omitempty"`
}

type statusStore struct {
	mu    sync.RWMutex
	value statusSnapshot
}

func newStatusStore() *statusStore {
	return &statusStore{
		value: statusSnapshot{
			ByCategory: newRunStats().ByCategory,
		},
	}
}

func (s *statusStore) startRun(startedAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.value.Running = true
	s.value.Runs++
	startedAt = startedAt.UTC()
	s.value.LastRunStartedAt = &startedAt
}

func (s *statusStore) finishRun(result runStats, runErr error, finishedAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.value.Running = false
	finishedAt = finishedAt.UTC()
	s.value.LastRunFinishedAt = &finishedAt
	s.value.ScannedEntries += result.ScannedEntries
	s.value.RecognizedFiles += result.RecognizedFiles
	s.value.Processed += result.Processed
	s.value.Planned += result.Planned
	s.value.Skipped += result.Skipped
	s.value.Errors += result.Errors
	for category, count := range result.ByCategory {
		s.value.ByCategory[category] += count
	}

	s.value.LastRunError = ""
	if runErr != nil {
		s.value.Errors++
		s.value.LastRunError = runErr.Error()
	}
}

func (s *statusStore) snapshot() statusSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := s.value
	snapshot.ByCategory = make(map[string]int, len(s.value.ByCategory))
	for category, count := range s.value.ByCategory {
		snapshot.ByCategory[category] = count
	}
	return snapshot
}

func statusHandler(status *statusStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(status.snapshot()); err != nil {
			log.Printf("cannot write status response: %v", err)
		}
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := fmt.Fprint(w, dashboardHTML); err != nil {
			log.Printf("cannot write dashboard response: %v", err)
		}
	})
	return mux
}

func runDaemon(dir string, dryRun bool, interval time.Duration, address string) error {
	if interval <= 0 {
		return fmt.Errorf("daemon interval must be greater than zero")
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen for status API on %q: %w", address, err)
	}

	status := newStatusStore()
	server := &http.Server{
		Handler:           statusHandler(status),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       time.Minute,
	}
	serverErrors := make(chan error, 1)
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()
	defer server.Close()
	log.Printf("status API listening on http://%s/status", listener.Addr())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runOnce := func() {
		startedAt := time.Now()
		status.startRun(startedAt)
		result, runErr := organize(dir, dryRun)
		status.finishRun(result, runErr, time.Now())
		if runErr != nil {
			log.Printf("sorting run failed: %v", runErr)
		}
	}
	runOnce()

	for {
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := server.Shutdown(shutdownCtx); err != nil {
				return fmt.Errorf("shut down status API: %w", err)
			}
			return nil
		case err := <-serverErrors:
			timer.Stop()
			return fmt.Errorf("serve status API: %w", err)
		case <-timer.C:
			runOnce()
		}
	}
}
