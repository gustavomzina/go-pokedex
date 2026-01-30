package pokeapi

type PokeapiResponse struct {
	Count       int            `json:"count"`
	NextUrl     *string        `json:"next"`
	PreviousUrl *string        `json:"previous"`
	Results     []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type LocationAreaPokemonEncounters struct {
	Id                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

//type Pokemon struct {
//	Name           string `json:"name"`
//	BaseExperience int    `json:"base_experience"`
//}
