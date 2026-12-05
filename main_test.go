package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestWorkersCheckConcurrentlyAndStop(t *testing.T) {
	started := make(chan string, 2)
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		started <- req.URL.Host
		<-req.Context().Done()
		return nil, req.Context().Err()
	})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := monitor(ctx, client, []string{"http://one.test", "http://two.test"}, time.Hour, time.Hour)
	seen := map[string]bool{}
	for len(seen) < 2 {
		select {
		case host := <-started:
			seen[host] = true
		case <-time.After(2 * time.Second):
			t.Fatal("both requests should start while the first is still pending")
		}
	}
	cancel()
	select {
	case _, open := <-results:
		if open {
			t.Fatal("shutdown produced an outage result")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("workers did not stop")
	}
}

func TestTimeoutThenRecovery(t *testing.T) {
	calls := 0
	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			<-req.Context().Done()
			return nil, req.Context().Err()
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	results := monitor(ctx, client, []string{"http://example.test"}, time.Millisecond, 10*time.Millisecond)
	if r := <-results; !errors.Is(r.err, context.DeadlineExceeded) {
		t.Fatalf("expected a timeout, got %+v", r)
	}
	if r := <-results; r.err != nil || r.status != http.StatusOK {
		t.Fatalf("expected the next check to succeed, got %+v", r)
	}
}

func TestFastResultsArrivesWhileSlowCheckIsPending(t *testing.T) {
	// the slow request has started
	slowStarted := make(chan struct{})

	client := &http.Client{Transport: transportFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host == "slow.test" {
			close(slowStarted)
			<-req.Context().Done()
			return nil, req.Context().Err()
		}

		select {
		case <-slowStarted:
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
	})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	targets := []string{"http://slow.test", "http://fast.test"}
	results := monitor(ctx, client, targets, time.Hour, time.Hour)

	select {
	case r := <-results:
		if r.target != "http://fast.test" || r.status != http.StatusOK || r.err != nil {
			t.Fatalf("expected the fast result to arrive first, got %+v", r)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the fast result should arrive while the slow request is still pending")
	}

}
