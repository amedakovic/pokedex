package main

import (
	"errors"
	"fmt"
)

func commandMapf(cfg *config, _ string) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.next)
	if err != nil {
		return err
	}

	cfg.next = locationsResp.Next
	cfg.previous = locationsResp.Previous

	fmt.Println("----------------Locations----------------")
	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println("-----------------------------------------")
	return nil
}

func commandMapb(cfg *config, _ string) error {
	if cfg.previous == nil {
		return errors.New("you're on the first page")
	}

	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.previous)
	if err != nil {
		return err
	}

	cfg.next = locationsResp.Next
	cfg.previous = locationsResp.Previous

	fmt.Println("----------------Locations----------------")
	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println("-----------------------------------------")
	return nil
}
