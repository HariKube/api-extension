package apiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDefaultDecisionMakerAccessors(t *testing.T) {
	if got := DefaultDecisionMakerURL(); got != defaultDecisionMakerURL {
		t.Errorf("DefaultDecisionMakerURL() = %q, want %q", got, defaultDecisionMakerURL)
	}
	if got := DefaultDecisionMakerTimeout(); got != defaultDecisionMakerTimeout {
		t.Errorf("DefaultDecisionMakerTimeout() = %v, want %v", got, defaultDecisionMakerTimeout)
	}
}

func TestInvokeDecisionMakerHTTP(t *testing.T) {
	request := &decisionSystemOneRequest{
		State: map[string]interface{}{"foo": "bar"},
		Questions: map[string]decisionQuestion{
			"contains": {Type: "boolean", Instructions: "is it sensitive?"},
		},
	}

	t.Run("success", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("method = %q, want POST", r.Method)
			}
			if ct := r.Header.Get("Content-Type"); ct != contentTypeJSON {
				t.Errorf("Content-Type = %q, want %q", ct, contentTypeJSON)
			}
			w.Header().Set("Content-Type", contentTypeJSON)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"answers": map[string]interface{}{"contains": true},
			})
		}))
		defer server.Close()

		resp, err := invokeDecisionMakerHTTP(context.Background(), server.URL, request)
		if err != nil {
			t.Fatalf("invokeDecisionMakerHTTP() error = %v", err)
		}
		if resp.Answers["contains"] != true {
			t.Errorf("answers[contains] = %v, want true", resp.Answers["contains"])
		}
	})

	t.Run("http error status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "upstream exploded", http.StatusInternalServerError)
		}))
		defer server.Close()

		_, err := invokeDecisionMakerHTTP(context.Background(), server.URL, request)
		if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "upstream exploded") {
			t.Errorf("error = %v, want status and body in message", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte("not json"))
		}))
		defer server.Close()

		if _, err := invokeDecisionMakerHTTP(context.Background(), server.URL, request); err == nil {
			t.Error("expected decode error, got nil")
		}
	})

	t.Run("empty answers", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"answers": map[string]interface{}{}})
		}))
		defer server.Close()

		_, err := invokeDecisionMakerHTTP(context.Background(), server.URL, request)
		if err == nil || !strings.Contains(err.Error(), "no answers") {
			t.Errorf("error = %v, want 'no answers'", err)
		}
	})

	t.Run("unreachable endpoint", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()

		if _, err := invokeDecisionMakerHTTP(ctx, "http://127.0.0.1:1/unreachable", request); err == nil {
			t.Error("expected connection error, got nil")
		}
	})
}
