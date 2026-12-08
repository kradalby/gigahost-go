package tfprovider_test

import (
	"testing"
	"time"

	gigahost "github.com/kradalby/gigahost-go/client"
)

func TestSweepableServer(t *testing.T) {
	start := time.Unix(1_800_000_000, 0)
	unnamed := func(created time.Time) gigahost.Server {
		return gigahost.Server{Label: "srv1.gigahost.no", Name: "srv1.gigahost.no", CreatedAt: created}
	}

	tests := []struct {
		name  string
		s     gigahost.Server
		since time.Time
		want  bool
	}{
		{"prefixed name", gigahost.Server{Label: "srv1.gigahost.no", Name: "tf-acc-x"}, time.Time{}, true},
		{"unnamed, no run start", unnamed(start.Add(time.Minute)), time.Time{}, false},
		{"unnamed, created during run", unnamed(start.Add(time.Minute)), start, true},
		{"unnamed, created before run", unnamed(start.Add(-time.Minute)), start, false},
		{"named real server during run", gigahost.Server{Label: "srv1.gigahost.no", Name: "web01", CreatedAt: start.Add(time.Minute)}, start, false},
	}
	for _, tt := range tests {
		if got := sweepableServer(tt.s, tt.since); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
