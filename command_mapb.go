package main

import (
	"fmt"

	"github.com/wkktoria/pokedexcli/internal/pokeapi"
)

func commandMapb(cfg *config, arg string) error {
	url := cfg.previous

	if url == "" {
		url = pokeapi.LocationAreaURL
	}

	response, err := pokeapi.GetLocations(url)
	if err != nil {
		return err
	}

	cfg.next = response.Next
	cfg.previous = response.Previous

	for _, location := range response.Results {
		fmt.Println(location.Name)
	}

	return nil
}
