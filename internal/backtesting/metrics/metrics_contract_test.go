package metrics

import (
	"testing"
	"time"
)

func TestCloseDealPositionRejectsInvalidPosition(t *testing.T) {
	trade, closed := closeDealPosition(nil, 1, 100, 0, 0, ReasonMarket, time.Time{}, time.Time{})
	if closed {
		t.Fatal("invalid position must not be reported as closed")
	}
	if trade != (Trade{}) {
		t.Fatalf("invalid close returned a trade: %#v", trade)
	}
}
