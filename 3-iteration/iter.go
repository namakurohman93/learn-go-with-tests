// Pakcage iteration is the third part of learn go with test
package iteration

import "strings"

func Repeat(character string, repeatedCount int) string {
	// var repeated strings.Builder
	// for range repeatedCount {
	// repeated.WriteString(character)
	// }
	// return repeated.String()
	return strings.Repeat(character, repeatedCount)
}
