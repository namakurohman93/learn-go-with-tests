package racer

import "testing"

func TestRace(t *testing.T) {
	slowURL := "slow.url.com"
	fastURL := "fast.url.com"

	want := fastURL
	got := Racer(slowURL, fastURL)

	if want != got {
		t.Errorf("got %q, want %q", got, want)
	}
}
