package pokeapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gustavomzina/pokedexcli/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
	cache      pokecache.Cache
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(cacheInterval),
	}
}

func (c *Client) ListLocations(pageURL *string) (PokeapiResponse, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	cacheRes, ok := c.cache.Get(url)
	if ok {
		var pokeapiResponse PokeapiResponse
		decoder := json.NewDecoder(bytes.NewBuffer(cacheRes))
		err := decoder.Decode(&pokeapiResponse)
		if err != nil {
			return PokeapiResponse{}, err
		}
		return pokeapiResponse, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokeapiResponse{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokeapiResponse{}, err
	}
	defer res.Body.Close()

	var pokeapiResponse PokeapiResponse
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokeapiResponse)
	if err != nil {
		return PokeapiResponse{}, err
	}
	b, err := json.Marshal(pokeapiResponse)
	c.cache.Add(url, b)

	return pokeapiResponse, nil
}

func (c *Client) ListPokemonWithinArea(locationName string) (LocationAreaPokemonEncounters, error) {
	url := baseURL + "/location-area/" + locationName
	cacheRes, ok := c.cache.Get(url)

	if ok {
		var locationAreaPokemonEncounters LocationAreaPokemonEncounters
		decoder := json.NewDecoder(bytes.NewBuffer(cacheRes))
		err := decoder.Decode(&locationAreaPokemonEncounters)
		if err != nil {
			return LocationAreaPokemonEncounters{}, err
		}
		return locationAreaPokemonEncounters, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaPokemonEncounters{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaPokemonEncounters{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return LocationAreaPokemonEncounters{}, errors.New("Not Found")
	}

	var locationAreaPokemonEncounters LocationAreaPokemonEncounters
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&locationAreaPokemonEncounters)
	if err != nil {
		return LocationAreaPokemonEncounters{}, err
	}

	b, err := json.Marshal(locationAreaPokemonEncounters)
	c.cache.Add(url, b)

	return locationAreaPokemonEncounters, nil
}

func (c *Client) GetPokemon(pokemonName string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + pokemonName
	cacheRes, ok := c.cache.Get(url)

	if ok {
		var pokemon Pokemon
		err := json.Unmarshal(cacheRes, &pokemon)
		if err != nil {
			return Pokemon{}, err
		}
		return pokemon, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	if res.StatusCode == 404 {
		return Pokemon{}, errors.New("Not Found")
	}

	var pokemon Pokemon
	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	b, err := json.Marshal(pokemon)
	c.cache.Add(url, b)

	return pokemon, nil
}
