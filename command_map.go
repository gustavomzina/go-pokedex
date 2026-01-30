package main

import "errors"

func commandMapf(cfg *config, args ...string) error {
	pokeapiResponse, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = pokeapiResponse.NextUrl
	cfg.prevLocationsURL = pokeapiResponse.PreviousUrl

	for _, area := range pokeapiResponse.Results {
		println(area.Name)
	}

	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	pokeapiResponse, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = pokeapiResponse.NextUrl
	cfg.prevLocationsURL = pokeapiResponse.PreviousUrl

	for _, area := range pokeapiResponse.Results {
		println(area.Name)
	}

	return nil
}
