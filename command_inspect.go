package main

import (
	"fmt"

	"github.com/fatih/color"
)

func commandInspect(cfg *config, arg string) error {
	details, ok := cfg.pokedex[arg]
	if !ok {
		color.Red("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", details.Name)
	fmt.Printf("Height: %d\n", details.Height)
	fmt.Printf("Weight: %d\n", details.Weight)
	fmt.Println("Stats:")
	for _, stat := range details.Stats {
		fmt.Printf("\t-%s: %d\n", stat.Name.Value, stat.Value)
	}
	fmt.Println("Types:")
	for _, t := range details.Types {
		fmt.Printf("\t-%s\n", t.Name.Value)
	}

	return nil
}
