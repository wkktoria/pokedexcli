package main

import (
	"fmt"
	"math/rand"

	"github.com/fatih/color"
	"github.com/wkktoria/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, arg string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", arg)

	response, err := pokeapi.GetPokemon(arg)
	if err != nil {
		return err
	}

	chance := rand.Intn(100)
	successRate := 100 / (1.0 + float64(response.BaseExperience)/100.0)
	success := float64(chance) < successRate

	if success {
		color.Green("%s was caught!\n", response.Name)
		cfg.pokedex[response.Name] = response
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		color.Red("%s escaped!\n", response.Name)
	}

	return nil
}
