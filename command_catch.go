package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("you must provide a pokemon name")
	}

	name := args[0]
	pokemon, err := cfg.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	rint := rand.Intn(pokemon.BaseExperience)

	if rint < (pokemon.BaseExperience / 3) {
		println(pokemon.Name + " escaped!")
		return nil
	}

	println(pokemon.Name + " was caught!")
	println("You may now inspect it with the inspect command.")
	cfg.pokedex[pokemon.Name] = pokemon

	return nil
}
