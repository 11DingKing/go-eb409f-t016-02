package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"microgrid-dispatch/internal/domain"
)

// newFreezeServer builds a server whose freeze lead is the given number of
// seconds, leaving every other policy value at the test defaults.
func newFreezeServer(t *testing.T, freezeLeadSec int) *Server {
	t.Helper()
	srv, _ := newServer(t)
	srv.cfg.FreezeLeadSec = freezeLeadSec
	return srv
}

func createWithDeadline(t *testing.T, srv *Server, id string, in time.Duration) (int, string) {
	t.Helper()
	deadline := time.Now().UTC().Add(in).Format(time.RFC3339)
	rec := do(t, srv.Routes(), http.MethodPost, "/tasks", createTaskRequest{
		ID: id, Team: "team-1", Cabin: "cabin-A", PowerKW: 6, Deadline: deadline,
	})
	return rec.Code, rec.Body.String()
}

// TestCreateTaskAcceptsDeadlineOutsideFreezeWindow checks that deadlines
// further away than the configured freeze lead are accepted.
func TestCreateTaskAcceptsDeadlineOutsideFreezeWindow(t *testing.T) {
	cases := []struct {
		freezeLeadSec int
		deadlineIn    time.Duration
	}{
		{freezeLeadSec: 60, deadlineIn: 10 * time.Minute},
		{freezeLeadSec: 60, deadlineIn: 2 * time.Hour},
		{freezeLeadSec: 1800, deadlineIn: 45 * time.Minute},
		{freezeLeadSec: 1800, deadlineIn: 26 * time.Hour},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("lead=%ds/deadline=%s", c.freezeLeadSec, c.deadlineIn), func(t *testing.T) {
			srv := newFreezeServer(t, c.freezeLeadSec)
			code, body := createWithDeadline(t, srv, fmt.Sprintf("ok-%d", i), c.deadlineIn)
			if code != http.StatusCreated {
				t.Fatalf("freeze lead %d seconds, deadline %s ahead: expected 201, got %d: %s",
					c.freezeLeadSec, c.deadlineIn, code, body)
			}
		})
	}
}

// TestCreateTaskRejectsDeadlineInsideFreezeWindow checks that deadlines closer
// than the configured freeze lead are still refused.
func TestCreateTaskRejectsDeadlineInsideFreezeWindow(t *testing.T) {
	cases := []struct {
		freezeLeadSec int
		deadlineIn    time.Duration
	}{
		{freezeLeadSec: 60, deadlineIn: 30 * time.Second},
		{freezeLeadSec: 1800, deadlineIn: 10 * time.Minute},
		{freezeLeadSec: 1800, deadlineIn: -time.Hour},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("lead=%ds/deadline=%s", c.freezeLeadSec, c.deadlineIn), func(t *testing.T) {
			srv := newFreezeServer(t, c.freezeLeadSec)
			code, body := createWithDeadline(t, srv, fmt.Sprintf("no-%d", i), c.deadlineIn)
			if code != http.StatusUnprocessableEntity {
				t.Fatalf("freeze lead %d seconds, deadline %s ahead: expected 422, got %d: %s",
					c.freezeLeadSec, c.deadlineIn, code, body)
			}
		})
	}
}

// TestCreateTaskAcceptedTaskIsRetrievable checks that a task accepted just
// outside the freeze window is stored and listed as pending.
func TestCreateTaskAcceptedTaskIsRetrievable(t *testing.T) {
	srv := newFreezeServer(t, 1800)
	code, body := createWithDeadline(t, srv, "near", 40*time.Minute)
	if code != http.StatusCreated {
		t.Fatalf("expected 201 for a deadline 40m ahead of a 1800s freeze lead, got %d: %s", code, body)
	}
	rec := do(t, srv.Routes(), http.MethodGet, "/tasks/near", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var got domain.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode task: %v", err)
	}
	if got.Status != domain.StatusPending {
		t.Fatalf("expected status pending, got %q", got.Status)
	}
}
