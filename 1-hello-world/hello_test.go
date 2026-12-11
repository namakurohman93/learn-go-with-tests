package helloworld

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("Arief", "")
		want := "Hello, Arief"
		assertCorrectMessage(t, got, want)
	})
	t.Run("empty string default to 'world'", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, world"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in Spanish", func(t *testing.T) {
		got := Hello("Rudolfo", "Spanish")
		want := "Hola, Rudolfo"
		assertCorrectMessage(t, got, want)
	})
	t.Run("in France", func(t *testing.T) {
		got := Hello("Antonio", "France")
		want := "Bonjour, Antonio"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
