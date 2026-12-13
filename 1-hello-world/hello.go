// Package helloworld is the first part of learn go with tests
package helloworld

const spanish = "Spanish"
const france = "France"
const englishHelloPrefix = "Hello, "
const spanishHelloPrefix = "Hola, "
const franceHelloPrefix = "Bonjour, "

func Hello(name, language string) string {
	if name == "" {
		name = "world"
	}

	return greetingPrefix(language) + name
}

func greetingPrefix(language string) (prefix string) {
	switch language {
	case spanish:
		prefix = spanishHelloPrefix
	case france:
		prefix = franceHelloPrefix
	default:
		prefix = englishHelloPrefix
	}
	return
}
