package tasks

import (
	"fmt"
	// "strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func CapitalizeName() {
	var name string
	fmt.Print("Enter the name: ")
	fmt.Scanf("%s", &name)

	// result := strings.Title(name) --> deprecated
	result := cases.Title(language.English).String(name)
	fmt.Println(result)
}
