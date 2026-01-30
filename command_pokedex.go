package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		println("Your Pokedex is empty")
		return nil
	}

	println("Your Pokedex:")
	for pokemonName := range cfg.pokedex {
		fmt.Println(" - " + pokemonName)
	}

	return nil
}
