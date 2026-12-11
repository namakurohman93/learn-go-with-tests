package iteration

import (
	"fmt"
	"testing"
)

func TestIteration(t *testing.T) {
	repeated := Repeat("a", 5)
	expected := "aaaaa"

	if repeated != expected {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func BenchmarkRepeat(b *testing.B) {
	b.Run("benchmark 5", func(b *testing.B) {
		for b.Loop() {
			Repeat("a", 5)
		}
	})
	b.Run("benchmark 64", func(b *testing.B) {
		for b.Loop() {
			Repeat("a", 64)
		}
	})
	b.Run("benchmark 1024", func(b *testing.B) {
		for b.Loop() {
			Repeat("a", 1024)
		}
	})
	b.Run("benchmark 100000", func(b *testing.B) {
		for b.Loop() {
			Repeat("a", 100000)
		}
	})
}

func ExampleRepeat() {
	output := Repeat("a", 5)
	fmt.Println(output)
	// Output: aaaaa
}
