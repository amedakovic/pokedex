package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl() {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userCommand := cleanInput(scanner.Text())
		if len(userCommand) <= 0 {
			continue
		}
		command, exists := commands[userCommand[0]]
		if exists {
			err := command.callback()
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	splitText := strings.Fields(lower)
	return splitText
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for command, desc := range commands {
		fmt.Printf("%s: %s\n", command, desc.description)
	}
	return nil
}
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}
