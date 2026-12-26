package main

import(
	"fmt"
	"golang.org/x/text/language"
)

func demoVulnParse() {
	tag, err := language.Parse("en-US")
	fmt.Println(tag, err)
}