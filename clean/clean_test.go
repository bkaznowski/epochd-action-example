package clean

import (
	"testing"
	"time"
)

func TestAlways(t *testing.T) {
	if time.Now().IsZero() {
		t.Error("there is no clock")
	}
}
