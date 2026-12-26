package near

import (
	"testing"
	"time"
)

func TestNear(t *testing.T) {
	if expires := time.Date(2028, 3, 14, 0, 0, 0, 0, time.UTC); !time.Now().Before(expires) {
		t.Errorf("the sample certificate expired on %s", expires.Format("2 January 2006"))
	}
}
