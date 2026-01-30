package main

import (
	"errors"
	"fmt"
	"strconv"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon, ok := cfg.pokedex[name]

	if !ok {
		return errors.New("Pokemon not found in the pokedex")
	}

	fmt.Println("Name: " + pokemon.Name)
	fmt.Println("Height: " + strconv.Itoa(pokemon.Height))

	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf(" -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, s := range pokemon.Types {
		fmt.Printf(" -%s\n", s.Type.Name)
	}

	return nil
}
