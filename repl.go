package main


import (
	"strings"
	)


func cleanInput(input_string string) []string {
	lower := strings.ToLower(input_string)
	split_string := strings.Split(lower, " ")
	return split_string

} 

