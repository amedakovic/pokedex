package main

import (
	"fmt"
)

func commandExplore(cfg *config, location string) error {
	fmt.Printf("Exploring %s...\n", location)
	pokemonList, err := cfg.pokeapiClient.ExploreLocation(location)
	if err != nil {
		return err
	}

	fmt.Println("Found pokemon:")
	for _, loc := range pokemonList.PokemonEncounters {
		fmt.Printf(" - %s\n", loc.Pokemon.Name)
	}
	return nil
}
