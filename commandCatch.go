package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, pokemon string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)
	pokemonInfo, err := cfg.pokeapiClient.PokemonInfo(pokemon)
	if err != nil {
		return err
	}

	catchThreshold := max(0, min(pokemonInfo.BaseExperience, 400))
	catch := rand.Intn(400)
	fmt.Printf("catch chance %d - catch try %d\n", catchThreshold, catch)
	if catch < catchThreshold {
		fmt.Printf("%s escaped!\n", pokemon)
	} else {
		fmt.Printf("%s was caught!\n", pokemon)
		_, hasPokemon := cfg.pokedex[pokemon]
		if !hasPokemon {
			cfg.pokedex[pokemon] = pokemonInfo
		}
	}
	return nil
}
