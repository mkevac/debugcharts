package debugcharts

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestDataHandlerDuringCollection(t *testing.T) {
	c := s.addConsumer()
	defer s.removeConsumer(c.id)

	// Read the chart data while the background collector is running.
	w := httptest.NewRecorder()
	dataHandler(w, httptest.NewRequest("GET", "/debug/charts/data", nil))
	select {
	case <-c.c:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for a chart update")
	}
}
