package main

import (
	"regexp"
)

var mentionRegex = regexp.MustCompile(`[<@!>]`)

func ExtractUserIDFromMention(mention string) string {
	return mentionRegex.ReplaceAllString(mention, "")
}
