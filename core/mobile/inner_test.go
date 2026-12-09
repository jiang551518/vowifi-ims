package mobile

import (
	"reflect"
	"testing"

	"vowifi/carrier"
)

func TestInnerFamilies(t *testing.T) {
	e := &Engine{}
	o2 := carrier.Match("234", "10", "giffgaff", "")
	if o2.InnerAddr != "ipv6" {
		t.Fatalf("O2 profile inner address = %q, want ipv6", o2.InnerAddr)
	}
	got, key := e.innerFamilies(o2, Config{}, "23410")
	if want := []string{"ipv6", "both", "ipv4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("O2 auto: %v, want %v", got, want)
	}
	ee := carrier.Match("234", "33", "EE", "")
	if got, _ := e.innerFamilies(ee, Config{}, "23433"); !reflect.DeepEqual(got, []string{"both", "ipv6", "ipv4"}) {
		t.Fatalf("default auto: %v", got)
	}
	if got, _ := e.innerFamilies(ee, Config{InnerAddr: "ipv4"}, "23433"); !reflect.DeepEqual(got, []string{"ipv4"}) {
		t.Fatalf("explicit: %v", got)
	}
	e.innerLearned = map[string]string{key: "ipv4"}
	if got, _ := e.innerFamilies(o2, Config{}, "23410"); got[0] != "ipv4" || len(got) != 3 {
		t.Fatalf("learned first: %v", got)
	}
}

func TestSubscriberRejection(t *testing.T) {
	for _, c := range []struct {
		t    uint16
		want bool
	}{{24, true}, {9003, true}, {11005, true}, {8195, false}, {36, false}, {14, false}, {10500, false}} {
		if got := subscriberRejection(c.t); got != c.want {
			t.Errorf("subscriberRejection(%d) = %v, want %v", c.t, got, c.want)
		}
	}
}
