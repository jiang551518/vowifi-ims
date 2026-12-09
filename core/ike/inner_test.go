package ike

import "testing"

func TestCPRequestFamilies(t *testing.T) {
	attrs := func(b []byte) (out []int) {
		for b = b[4:]; len(b) >= 4; b = b[4:] {
			out = append(out, int(b[0])<<8|int(b[1]))
		}
		return
	}
	for _, c := range []struct {
		no4, no6 bool
		want     []int
		ts       int
	}{
		{false, false, []int{1, 3, 20, 8, 10, 21}, 2},
		{true, false, []int{8, 10, 21}, 1},
		{false, true, []int{1, 3, 20}, 1},
	} {
		s := &Session{cfg: Config{NoIPv4: c.no4, NoIPv6: c.no6}}
		got := attrs(s.cpRequest())
		if len(got) != len(c.want) {
			t.Fatalf("no4=%v no6=%v: attrs %v, want %v", c.no4, c.no6, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("no4=%v no6=%v: attrs %v, want %v", c.no4, c.no6, got, c.want)
			}
		}
		if n := len(s.trafficSelectors()); n != c.ts {
			t.Fatalf("no4=%v no6=%v: %d traffic selectors, want %d", c.no4, c.no6, n, c.ts)
		}
	}
	cfg := Config{NoIPv4: true, NoIPv6: true}
	cfg.defaults()
	if cfg.NoIPv4 || cfg.NoIPv6 {
		t.Fatal("excluding both families must fall back to dual stack")
	}
}
