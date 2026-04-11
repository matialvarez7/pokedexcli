package main

import (
	"fmt"

	"github.com/matialvarez7/pokedexcli/internal/pokeapi"
)

func commandMapB(cfg *config) error {
	var url string

	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		url = cfg.Previous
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
