package main

import (
	"fmt"
)

func commandInspect(cfg *config, pokemon string) error {
	pokemonInfo, inPokedex := cfg.pokedex[pokemon]
	if !inPokedex {
		fmt.Printf("%s still not caught!\n", pokemon)
		return nil
	}
	fmt.Printf("Name: %s\n", pokemonInfo.Name)
	fmt.Printf("Height: %d\n", pokemonInfo.Height)
	fmt.Printf("Weight: %d\n", pokemonInfo.Weight)
	fmt.Println("Stats:")
	pokemonStats := map[string]int{}
	for _, stat := range pokemonInfo.Stats {
		pokemonStats[stat.Stat.Name] = stat.BaseStat
	}
	fmt.Printf("  -hp: %d\n", pokemonStats["hp"])
	fmt.Printf("  -attack: %d\n", pokemonStats["attack"])
	fmt.Printf("  -defense: %d\n", pokemonStats["defense"])
	fmt.Printf("  -special-attack: %d\n", pokemonStats["special-attack"])
	fmt.Printf("  -special-defense: %d\n", pokemonStats["special-defense"])
	fmt.Printf("  -speed: %d\n", pokemonStats["speed"])
	fmt.Println("Types:")
	for _, pokemonType := range pokemonInfo.Types {
		fmt.Printf("  - %s\n", pokemonType.Type.Name)
	}
	return nil
}
