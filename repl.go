package main


import (
	"strings"
	"bufio"
	"os"
	"fmt"
	)

type cliCommand struct{
	name 		string
	description 	string
	callback 	func()error
}

var commands = map [string]cliCommand{

	"exit": {
		name: "exit",
		description:"Exit the Pokedex",
		callback: commandExit,
	},

	"help":{
		name:"help", 
		description: "Prints a list of useful commands",
		callback: commandHelp,
	},
}


func cleanInput(input_string string) []string {
	lower := strings.ToLower(input_string)
	split_string := strings.Split(lower, " ")
	return split_string

} 

func startRepl(){

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		user_input := scanner.Text()
		cleaned_user_input := cleanInput(user_input)

		if len(cleaned_user_input) == 0{
			continue
		}

		command, ok := commands[cleaned_user_input[0]]
		if !ok{
			fmt.Print("unknown command\n")
			continue
		}
		command.callback()
		
	}
}

