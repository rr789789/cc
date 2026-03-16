package device

import "testing"

func TestHubUpdateAndGet(t *testing.T) {
	h := NewHub(64)
	h.MarkOnline("d1")
	h.Update(Message{DeviceID: "d1", Timestamp: 1, Metrics: map[string]float64{"temp": 1}})

	st, ok := h.Get("d1")
	if !ok {
		t.Fatal("state missing")
	}
	if !st.Online {
		t.Fatal("expected online")
	}
	if st.Metrics["temp"] != 1 {
		t.Fatalf("unexpected metric: %+v", st.Metrics)
	}
}
