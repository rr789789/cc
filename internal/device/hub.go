package device

import (
	"hash/fnv"
	"sync"
	"time"
)

type Message struct {
	DeviceID  string             `json:"device_id"`
	Timestamp int64              `json:"timestamp"`
	Metrics   map[string]float64 `json:"metrics"`
}

type State struct {
	DeviceID  string             `json:"device_id"`
	LastSeen  int64              `json:"last_seen"`
	Metrics   map[string]float64 `json:"metrics"`
	Online    bool               `json:"online"`
	UpdatedAt time.Time          `json:"updated_at"`
}

type shard struct {
	mu    sync.RWMutex
	state map[string]State
}

type Hub struct {
	shards  []shard
	online  sync.Map // deviceID -> struct{}
	nShards uint32
}

func NewHub(n int) *Hub {
	if n < 16 {
		n = 64
	}
	hs := make([]shard, n)
	for i := range hs {
		hs[i].state = make(map[string]State)
	}
	return &Hub{shards: hs, nShards: uint32(n)}
}

func (h *Hub) MarkOnline(deviceID string) {
	h.online.Store(deviceID, struct{}{})
}

func (h *Hub) MarkOffline(deviceID string) {
	h.online.Delete(deviceID)
	sh := h.getShard(deviceID)
	sh.mu.Lock()
	st, ok := sh.state[deviceID]
	if ok {
		st.Online = false
		st.UpdatedAt = time.Now().UTC()
		sh.state[deviceID] = st
	}
	sh.mu.Unlock()
}

func (h *Hub) Update(msg Message) State {
	sh := h.getShard(msg.DeviceID)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	metrics := make(map[string]float64, len(msg.Metrics))
	for k, v := range msg.Metrics {
		metrics[k] = v
	}

	_, isOnline := h.online.Load(msg.DeviceID)
	st := State{
		DeviceID:  msg.DeviceID,
		LastSeen:  msg.Timestamp,
		Metrics:   metrics,
		Online:    isOnline,
		UpdatedAt: time.Now().UTC(),
	}
	sh.state[msg.DeviceID] = st
	return st
}

func (h *Hub) Get(deviceID string) (State, bool) {
	sh := h.getShard(deviceID)
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	st, ok := sh.state[deviceID]
	return st, ok
}

func (h *Hub) getShard(deviceID string) *shard {
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(deviceID))
	idx := hasher.Sum32() % h.nShards
	return &h.shards[idx]
}
