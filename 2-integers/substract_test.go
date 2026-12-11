package integers

import (
	"fmt"
	"testing"
)

func TestSubs(t *testing.T) {
	subs := Subs(4, 2)
	expected := 2

	if subs != expected {
		t.Errorf("expected '%d' but got '%d'", expected, subs)
	}
}

func ExampleSubs() {
	subs := Subs(4, 2)
	fmt.Println(subs)
	// Output: 2
}
