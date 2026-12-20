// Package dictionary is the seventh module of learn go with tests
package dictionary

const ErrNotFound = DictionaryErr("could not find the word you were looking for")
const ErrWordExists = DictionaryErr("could not add new word, word exists")
const ErrWordDoesNotExists = DictionaryErr("could not perform operation on word because it does not exists")

type Dictionary map[string]string

func (d Dictionary) Search(word string) (string, error) {
	if definition, ok := d[word]; ok {
		return definition, nil
	}
	return "", ErrNotFound
}

func (d Dictionary) Add(word, definition string) error {
	if _, ok := d[word]; ok {
		return ErrWordExists
	}
	d[word] = definition
	return nil
}

func (d Dictionary) Update(word, definition string) error {
	if _, ok := d[word]; !ok {
		return ErrWordDoesNotExists
	}
	d[word] = definition
	return nil
}

func (d Dictionary) Delete(word string) error {
	if _, ok := d[word]; !ok {
		return ErrWordDoesNotExists
	}
	delete(d, word)
	return nil
}

type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}
