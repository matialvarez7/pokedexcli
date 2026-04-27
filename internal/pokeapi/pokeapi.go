package pokeapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

const (
	baseURL = "https://pokeapi.co/api/v2"
)

func (c *Client) ListLocations(pageURL *string) (LocationArea, error) {

	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	data, ok := c.cache.Get(url)
	if ok {
		log.Println("Se está usando el cache")
		locationsResp := LocationArea{}
		err := json.Unmarshal(data, &locationsResp)
		if err != nil {
			return LocationArea{}, err
		}

		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, err
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return LocationArea{}, err
	}

	c.cache.Add(url, data)

	locationsResp := LocationArea{}
	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return LocationArea{}, err
	}

	return locationsResp, nil
}

func (c *Client) PokemonEncounters(locationName string) ([]PokemonEncounters, error) {

	url := baseURL + "/location-area/" + locationName

	data, ok := c.cache.Get(url)
	if ok {
		log.Println("Se está usando el cache")
		locationAreaData := LocationAreaData{}
		err := json.Unmarshal(data, &locationAreaData)
		if err != nil {
			return nil, err
		}

		return locationAreaData.PokemonEncounters, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	c.cache.Add(url, data)

	locationAreaData := LocationAreaData{}
	err = json.Unmarshal(data, &locationAreaData)
	if err != nil {
		return nil, err
	}

	return locationAreaData.PokemonEncounters, nil
}

func (c *Client) PokemonInfo(name string) (PokemonInfo, error) {
	url := baseURL + "/pokemon/" + name

	data, ok := c.cache.Get(url)
	if ok {
		log.Println("Se está usando el cache")
		pokemonInfo := PokemonInfo{}
		err := json.Unmarshal(data, &pokemonInfo)
		if err != nil {
			return PokemonInfo{}, err
		}

		return pokemonInfo, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonInfo{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonInfo{}, err
	}
	defer resp.Body.Close()

	data, err = io.ReadAll(resp.Body)
	if err != nil {
		return PokemonInfo{}, err
	}

	c.cache.Add(url, data)

	var pokemonInfo PokemonInfo
	err = json.Unmarshal(data, &pokemonInfo)
	if err != nil {
		return PokemonInfo{}, err
	}

	return pokemonInfo, nil

}
