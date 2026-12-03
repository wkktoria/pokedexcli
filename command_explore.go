package main

import (
	"fmt"

	"github.com/wkktoria/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, arg string) error {
	fmt.Printf("Exploring %s...", arg)

	response, err := pokeapi.GetLocationAreaEncounters(arg)
	if err != nil {
		return err
	}

	for _, encounter := range response.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}
