package engine

import (
	"context"
	"log"
	"sync"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/config"
	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/webhook"
)

// webhook_queue_size bounds how many alerts wait for one slow webhook. Past
// it the newest alert for that webhook is dropped (and logged) rather than
// letting memory grow without limit behind a dead endpoint.
const webhook_queue_size = 32

type webhook_job struct {
	cfg  config.WebhookConfig
	body []byte
}

// webhook_sender sends webhook bodies off the dispatch path. Each webhook
// (by URL) gets its own bounded queue and goroutine: a slow or dead endpoint
// then delays only its own later alerts, never reminders, desktop
// notifications or other webhooks, and alerts to one webhook still go out in
// the order they were queued. Send errors are logged by the sender.
type webhook_sender struct {
	ctx  context.Context
	wg   *sync.WaitGroup
	send func(context.Context, config.WebhookConfig, []byte) error

	mu     sync.Mutex
	queues map[string]chan webhook_job
}

func new_webhook_sender(ctx context.Context, wg *sync.WaitGroup) *webhook_sender {
	return &webhook_sender{ctx: ctx, wg: wg, send: webhook.Send, queues: map[string]chan webhook_job{}}
}

// submit queues body for cfg and returns at once. It must be called from a
// goroutine the engine's wait group already counts, so the new sender
// goroutine is registered before Stop can start waiting.
func (s *webhook_sender) submit(cfg config.WebhookConfig, body []byte) {
	s.mu.Lock()
	q, ok := s.queues[cfg.URL]
	if !ok {
		q = make(chan webhook_job, webhook_queue_size)
		s.queues[cfg.URL] = q
		s.wg.Add(1)
		go s.drain(q)
	}
	s.mu.Unlock()

	select {
	case q <- webhook_job{cfg, body}:
	default:
		// The URL may hold a token, so it is not logged.
		log.Printf("webhook queue full (%d waiting): dropping an alert for a webhook that is not answering", webhook_queue_size)
	}
}

func (s *webhook_sender) drain(q chan webhook_job) {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case j := <-q:
			if err := s.send(s.ctx, j.cfg, j.body); err != nil {
				log.Printf("send webhook: %v", err)
			}
		}
	}
}

// send_webhook delivers body to wh: queued in the background while the engine
// runs, sent inline when it is not running (a direct tick, as in tests).
func (e *Engine) send_webhook(ctx context.Context, wh config.WebhookConfig, body []byte) {
	if s := e.webhooks.Load(); s != nil {
		s.submit(wh, body)
		return
	}
	if err := webhook.Send(ctx, wh, body); err != nil {
		log.Printf("send webhook: %v", err)
	}
}
