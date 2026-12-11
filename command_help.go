package main

import (
	"fmt"
)

func commandHelp() error{
	help_string := "Displays a help message"
	fmt.Printf("Welcome to the Pokedex!\nUsage:\nhelp: %v\nexit: Exit the Pokedex\n", help_string)
	return nil
}

