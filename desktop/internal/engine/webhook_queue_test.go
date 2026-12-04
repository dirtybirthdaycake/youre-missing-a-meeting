package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/calendar"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
)

// A webhook that never answers must not hold up the dispatch loop, desktop
// notifications or another webhook.
func TestDispatch_SlowWebhookDoesNotBlockOthers(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	defer close(release)

	fast_hit := make(chan struct{}, 4)
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fast_hit <- struct{}{}
	}))
	defer fast.Close()

	cal_srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ics_reminder_now()))
	}))
	defer cal_srv.Close()

	s, _ := calendar.LoadState(t.TempDir())
	e := New(config.Settings{
		CheckIntervalSeconds: 1,
		LateWindowMinutes:    10,
		Calendars:            []config.CalendarConfig{{URL: cal_srv.URL, ReminderMinutes: []int{5}}},
		Webhooks: []config.WebhookConfig{
			{URL: slow.URL, Format: config.FormatJSON},
			{URL: fast.URL, Format: config.FormatJSON},
		},
	}, s, nil, "")
	e.Start()
	defer e.Stop()

	select {
	case <-fast_hit:
	case <-time.After(3 * time.Second):
		t.Fatal("a webhook behind a stuck one was not called")
	}
}

func TestWebhookSender_KeepsOrderPerWebhook(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	s := new_webhook_sender(ctx, &wg)
	var mu sync.Mutex
	got := map[string][]string{}
	done := make(chan struct{}, 8)
	s.send = func(_ context.Context, cfg config.WebhookConfig, body []byte) error {
		mu.Lock()
		got[cfg.URL] = append(got[cfg.URL], string(body))
		mu.Unlock()
		done <- struct{}{}
		return nil
	}
	a, b := config.WebhookConfig{URL: "http://a"}, config.WebhookConfig{URL: "http://b"}
	for _, body := range []string{"1", "2", "3"} {
		s.submit(a, []byte(body))
	}
	s.submit(b, []byte("x"))
	for i := 0; i < 4; i++ {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("sends did not finish")
		}
	}
	cancel()
	wg.Wait()
	mu.Lock()
	defer mu.Unlock()
	if g := got["http://a"]; len(g) != 3 || g[0] != "1" || g[1] != "2" || g[2] != "3" {
		t.Errorf("order for a = %v, want 1 2 3", g)
	}
	if g := got["http://b"]; len(g) != 1 {
		t.Errorf("b = %v", g)
	}
}

func TestWebhookSender_BoundedQueueDropsNewest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	s := new_webhook_sender(ctx, &wg)
	started := make(chan struct{})
	block := make(chan struct{})
	var mu sync.Mutex
	sent := 0
	s.send = func(ctx context.Context, _ config.WebhookConfig, _ []byte) error {
		mu.Lock()
		sent++
		first := sent == 1
		mu.Unlock()
		if first {
			close(started)
			select {
			case <-block:
			case <-ctx.Done():
			}
		}
		return nil
	}
	wh := config.WebhookConfig{URL: "http://dead"}
	s.submit(wh, []byte("0"))
	<-started
	// One job is in flight; the queue holds webhook_queue_size more and the
	// rest are dropped without blocking.
	for i := 0; i < webhook_queue_size+10; i++ {
		s.submit(wh, []byte("n"))
	}
	close(block)
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		n := sent
		mu.Unlock()
		if n == 1+webhook_queue_size {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("sent %d, want %d", n, 1+webhook_queue_size)
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	wg.Wait()
}
