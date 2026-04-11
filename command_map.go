package main

import (
	"fmt"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func commandMap(cfg *config) error {
	var url string

	if cfg.Next == "" {
		url = "https://pokeapi.co/api/v2/location-area"
	} else {
		url = cfg.Next
	}

	data, err := pokeapi.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, result := range data.Results {
		fmt.Println(result.Name)
	}

	cfg.Next = data.Next
	if data.Previous != nil {
		cfg.Previous = *data.Previous
	} else {
		cfg.Previous = ""
	}
	return nil
}
