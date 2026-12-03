package main

import "github.com/wkktoria/pokedexcli/internal/pokeapi"

func main() {
	var cfg = config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays the names of the next 20 location areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the names of previous 20 location areas",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore <area_name>",
				description: "Displays the list of all the Pokemon located at the <area_name>",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch <pokemon>",
				description: "Tries to catch a Pokemon and adds it to the Pokedex if successful",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect <pokemon>",
				description: "Display the details about a Pokemon",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Display the names of the Pokemon you caught",
				callback:    commandPokedex,
			},
		},
		pokedex: make(map[string]pokeapi.Pokemon),
	}

	startRepl(&cfg)
}
