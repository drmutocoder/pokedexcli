package main

import (
	"os"
	"fmt"
)

func commandExit() error{
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

