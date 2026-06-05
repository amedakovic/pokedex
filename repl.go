package main

import (
	"bufio"
	"fmt"
	pokeapi "github.com/amedakovic/pokecli/internal/pokeapi"
	"os"
	"strings"
)

type config struct {
	pokeapiClient pokeapi.Client
	pokedex       map[string]pokeapi.PokemonInfo
	previous      *string
	next          *string
}

type mapCommand struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func startRepl(config *config) {
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := cleanInput(scanner.Text())
		if len(userInput) <= 0 {
			continue
		}
		command, exists := commands[userInput[0]]
		if exists {
			userString := ""
			if len(userInput) >= 2 {
				userString = userInput[1]
			}
			err := command.callback(config, userString)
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

func commandExit(cfg *config, _ string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, _ string) error {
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
		"map": {
			name:        "map",
			description: "Get location of the next 20 locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get location of the last 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Get a list of pokemon at the location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Get details of all pokemon in the pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Get caught pokemon",
			callback:    commandPokedex,
		},
	}
}
