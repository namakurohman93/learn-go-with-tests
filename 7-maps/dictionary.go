// Package dictionary is the seventh module of learn go with tests
package dictionary

type Dictionary map[string]string

func (d Dictionary) Search(word string) (string, error) {
	return d[word], nil
}
