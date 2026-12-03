package main

import "fmt"

func commandPokedex(cfg *config, arg string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokedex {
		fmt.Printf("\t %s\n", pokemon.Name)
	}

	return nil
}
