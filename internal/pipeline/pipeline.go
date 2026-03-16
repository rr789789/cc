package pipeline

import (
	"context"
	"expvar"
	"log"
	"sync"
	"time"

	"github.com/example/mpv-platform/internal/device"
	"github.com/example/mpv-platform/internal/rule"
)

type Pipeline struct {
	queue   chan device.Message
	hub     *device.Hub
	engine  *rule.Engine
	workers int
	wg      sync.WaitGroup

	enqueued     *expvar.Int
	dropped      *expvar.Int
	processed    *expvar.Int
	ruleTriggers *expvar.Int
}

func New(queueSize, workers int, hub *device.Hub, engine *rule.Engine) *Pipeline {
	return &Pipeline{
		queue:        make(chan device.Message, queueSize),
		hub:          hub,
		engine:       engine,
		workers:      workers,
		enqueued:     expvar.NewInt("messages_enqueued_total"),
		dropped:      expvar.NewInt("messages_dropped_total"),
		processed:    expvar.NewInt("messages_processed_total"),
		ruleTriggers: expvar.NewInt("rule_triggers_total"),
	}
}

func (p *Pipeline) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(ctx)
	}
}

func (p *Pipeline) Stop() {
	close(p.queue)
	p.wg.Wait()
}

func (p *Pipeline) Enqueue(msg device.Message) bool {
	select {
	case p.queue <- msg:
		p.enqueued.Add(1)
		return true
	default:
		p.dropped.Add(1)
		return false
	}
}

func (p *Pipeline) worker(ctx context.Context) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-p.queue:
			if !ok {
				return
			}
			if msg.Timestamp == 0 {
				msg.Timestamp = time.Now().UnixMilli()
			}
			_ = p.hub.Update(msg)
			events := p.engine.Evaluate(msg)
			if len(events) > 0 {
				p.ruleTriggers.Add(int64(len(events)))
				for _, ev := range events {
					log.Printf("rule_trigger rule=%s device=%s metric=%s value=%f threshold=%f", ev.RuleID, ev.DeviceID, ev.Metric, ev.Value, ev.Threshold)
				}
			}
			p.processed.Add(1)
		}
	}
}
