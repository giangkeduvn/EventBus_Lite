package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("EventBus_Lite")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
