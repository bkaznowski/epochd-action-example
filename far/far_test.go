package far

import (
	"testing"
	"time"
)

func TestFar(t *testing.T) {
	if expires := time.Date(2035, 6, 1, 0, 0, 0, 0, time.UTC); !time.Now().Before(expires) {
		t.Errorf("the sample certificate expired on %s", expires.Format("2 January 2006"))
	}
}
