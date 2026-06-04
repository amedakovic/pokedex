package main

import (
	"time"

	pokeapi "github.com/amedakovic/pokecli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Second)
	cfg := &config{
		pokeapiClient: pokeClient,
		pokedex:       map[string]pokeapi.PokemonInfo{},
	}

	startRepl(cfg)
}
