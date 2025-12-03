package helpers

import (
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func ToTitle(s string) string {
	// Create a title caser for undefined language (general purpose)
	caser := cases.Title(language.English)

	// Apply the title casing to the string
	return caser.String(s)
}
