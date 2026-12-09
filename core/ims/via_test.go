package ims

import "testing"

func TestViaSentByPort(t *testing.T) {
	for _, c := range []struct {
		via   string
		port  int
		rport bool
	}{
		{"SIP/2.0/UDP [2a04:4a44:5:4::8]:7000;branch=z9hG4bKe2;_aluscr_", 7000, false},
		{"SIP/2.0/TCP [2a04::1]:38824;branch=z9hG4bK28;rport", 38824, true},
		{"SIP/2.0/UDP 10.0.0.1:5060;rport=5062;branch=x", 5060, true},
		{"SIP/2.0/UDP [2a04::8];branch=x", 0, false},
		{"SIP/2.0/UDP pcscf.example.org;branch=x", 0, false},
		{"SIP/2.0/UDP 10.0.0.1:7000;branch=a, SIP/2.0/UDP 10.0.0.2:5060;rport", 7000, false},
	} {
		p, r := viaSentByPort(c.via)
		if p != c.port || r != c.rport {
			t.Errorf("%q: got %d,%v want %d,%v", c.via, p, r, c.port, c.rport)
		}
	}
}
