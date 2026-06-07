package discord

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected application/json, got %s", r.Header.Get("Content-Type"))
		}

		var payload WebhookPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode error: %v", err)
		}
		if payload.Content != "test message" {
			t.Errorf("content = %s, want 'test message'", payload.Content)
		}
		if payload.Flags != 4 {
			t.Errorf("flags = %d, want 4", payload.Flags)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := SendMessage(server.URL, "test message")
	if err != nil {
		t.Errorf("SendMessage error: %v", err)
	}
}

func TestSendMessageNoContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	err := SendMessage(server.URL, "test")
	if err != nil {
		t.Errorf("204 should be success, got: %v", err)
	}
}

func TestSendMessageServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	err := SendMessage(server.URL, "test")
	if err == nil {
		t.Error("expected error for 500")
	}
}

func TestSendMessageBadRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	err := SendMessage(server.URL, "test")
	if err == nil {
		t.Error("expected error for 400")
	}
}

func TestSendMessageConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	serverURL := server.URL
	server.Close()

	err := SendMessage(serverURL, "test")
	if err == nil {
		t.Error("expected connection error to closed server")
	}
}
