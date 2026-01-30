package api

import (
	"encoding/json"
	"errors"
	"net/http"
)

type PokeapiResponse struct {
	Count       int            `json:"count"`
	NextUrl     string         `json:"next"`
	PreviousUrl string         `json:"previous"`
	Results     []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

var pokeapiResponse = &PokeapiResponse{
	NextUrl:     "https://pokeapi.co/api/v2/location-area/",
	PreviousUrl: "https://pokeapi.co/api/v2/location-area/",
}

func GetNextAreas() ([]string, error) {
	return getAreas(pokeapiResponse.NextUrl)
}

func GetPreviousAreas() ([]string, error) {
	return getAreas(pokeapiResponse.PreviousUrl)
}

func getAreas(url string) ([]string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, errors.New("error creating request")
	}

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("error making request")
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return nil, errors.New("Response failed")
	}

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(pokeapiResponse)
	if err != nil {
		return nil, errors.New("Error decoding response")
	}

	areas := []string{}
	for _, location := range pokeapiResponse.Results {
		areas = append(areas, location.Name)
	}

	return areas, nil
}
