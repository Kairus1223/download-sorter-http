package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOrganizeDryRunDoesNotCreateCategoryDirectory(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "photo.jpg")
	if err := os.WriteFile(source, []byte("image"), 0o600); err != nil {
		t.Fatal(err)
	}

	stats, err := organize(dir, true)
	if err != nil {
		t.Fatal(err)
	}

	if stats.Planned != 1 || stats.Processed != 0 {
		t.Fatalf("dry-run stats = planned %d, processed %d; want 1 and 0", stats.Planned, stats.Processed)
	}
	if _, err := os.Stat(filepath.Join(dir, "Images")); !os.IsNotExist(err) {
		t.Fatalf("dry-run should not create category directory, stat error = %v", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("dry-run should leave source file in place: %v", err)
	}
}

func TestOrganizeCountsSuccessfulMovesByCategory(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"photo.jpg":   "image",
		"report.pdf":  "document",
		"unknown.bin": "unknown",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := organize(dir, false)
	if err != nil {
		t.Fatal(err)
	}

	if stats.Processed != 2 || stats.RecognizedFiles != 2 || stats.Skipped != 1 {
		t.Fatalf("unexpected run stats: %+v", stats)
	}
	if stats.ByCategory["Images"] != 1 || stats.ByCategory["Documents"] != 1 {
		t.Fatalf("unexpected category counts: %v", stats.ByCategory)
	}
}

func TestStatusHandlerReturnsCumulativeStats(t *testing.T) {
	status := newStatusStore()
	startedAt := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	finishedAt := startedAt.Add(time.Second)
	status.startRun(startedAt)

	runningRequest := httptest.NewRequest(http.MethodGet, "/status", nil)
	runningResponse := httptest.NewRecorder()
	statusHandler(status).ServeHTTP(runningResponse, runningRequest)
	var running statusSnapshot
	if err := json.Unmarshal(runningResponse.Body.Bytes(), &running); err != nil {
		t.Fatal(err)
	}
	if !running.Running {
		t.Fatal("status should report an in-progress sorting run")
	}

	result := newRunStats()
	result.ScannedEntries = 4
	result.RecognizedFiles = 3
	result.Processed = 2
	result.Planned = 1
	result.Skipped = 1
	result.Errors = 1
	result.ByCategory["Images"] = 2
	status.finishRun(result, nil, finishedAt)

	request := httptest.NewRequest(http.MethodGet, "/status", nil)
	response := httptest.NewRecorder()
	statusHandler(status).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /status returned %d; want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q; want application/json", contentType)
	}

	var got statusSnapshot
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Running || got.Runs != 1 || got.Processed != 2 || got.ByCategory["Images"] != 2 {
		t.Fatalf("unexpected status response: %+v", got)
	}
	if got.LastRunStartedAt == nil || !got.LastRunStartedAt.Equal(startedAt) {
		t.Fatalf("unexpected last run start time: %v", got.LastRunStartedAt)
	}
	if got.LastRunFinishedAt == nil || !got.LastRunFinishedAt.Equal(finishedAt) {
		t.Fatalf("unexpected last run finish time: %v", got.LastRunFinishedAt)
	}
}

func TestStatusHandlerRejectsNonGet(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/status", nil)
	response := httptest.NewRecorder()
	statusHandler(newStatusStore()).ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /status returned %d; want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if allow := response.Header().Get("Allow"); allow != http.MethodGet {
		t.Fatalf("Allow = %q; want GET", allow)
	}
}

func TestDashboardHandlerServesHTML(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	statusHandler(newStatusStore()).ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET / returned %d; want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q; want text/html", contentType)
	}
	for _, content := range []string{"Download Sorter", "Перемещения по категориям", `fetch("/status"`} {
		if !strings.Contains(response.Body.String(), content) {
			t.Errorf("dashboard HTML does not contain %q", content)
		}
	}
}
