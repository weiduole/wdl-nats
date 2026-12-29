package router

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern string
		subject string
		want    bool
	}{
		{"live.room.*", "live.room.begin", true},
		{"live.room.*", "live.room.sub.begin", false},
		{"live.>", "live.room.begin", true},
		{"live.>", "live", false},
		{">", "any.subject.here", true},
		{"", "live.room.begin", false},
		{"live.room.begin", "live.room.begin", true},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.subject); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.subject, got, c.want)
		}
	}
}
