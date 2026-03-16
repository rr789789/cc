package rule

import (
	"fmt"
	"sync"

	"github.com/example/mpv-platform/internal/device"
)

type Operator string

const (
	OpGT Operator = "gt"
	OpLT Operator = "lt"
)

type Rule struct {
	ID        string   `json:"id"`
	Metric    string   `json:"metric"`
	Operator  Operator `json:"operator"`
	Threshold float64  `json:"threshold"`
	Message   string   `json:"message"`
}

type Event struct {
	RuleID    string  `json:"rule_id"`
	DeviceID  string  `json:"device_id"`
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Message   string  `json:"message"`
}

type Engine struct {
	mu    sync.RWMutex
	rules []Rule
}

func NewEngine(defaultRules []Rule) *Engine {
	cp := append([]Rule(nil), defaultRules...)
	return &Engine{rules: cp}
}

func (e *Engine) AddRule(r Rule) error {
	if r.ID == "" || r.Metric == "" {
		return fmt.Errorf("invalid rule")
	}
	if r.Operator != OpGT && r.Operator != OpLT {
		return fmt.Errorf("unsupported operator: %s", r.Operator)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules = append(e.rules, r)
	return nil
}

func (e *Engine) Evaluate(msg device.Message) []Event {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if len(e.rules) == 0 {
		return nil
	}

	var out []Event
	for _, r := range e.rules {
		v, ok := msg.Metrics[r.Metric]
		if !ok {
			continue
		}
		if trigger(r.Operator, v, r.Threshold) {
			out = append(out, Event{
				RuleID:    r.ID,
				DeviceID:  msg.DeviceID,
				Metric:    r.Metric,
				Value:     v,
				Threshold: r.Threshold,
				Message:   r.Message,
			})
		}
	}
	return out
}

func trigger(op Operator, value, threshold float64) bool {
	switch op {
	case OpGT:
		return value > threshold
	case OpLT:
		return value < threshold
	default:
		return false
	}
}
