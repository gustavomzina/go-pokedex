package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a location name")
	}

	name := args[0]
	locationAreaPokemonEncounters, err := cfg.pokeapiClient.ListPokemonWithinArea(name)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationAreaPokemonEncounters.Name)
	fmt.Println("Found Pokemon: ")
	for _, encounter := range locationAreaPokemonEncounters.PokemonEncounters {
		fmt.Println(" - " + encounter.Pokemon.Name)
	}

	return nil
}
