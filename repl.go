package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/wkktoria/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *config, param string) error
}

type config struct {
	commands map[string]cliCommand
	next     string
	previous string
	pokedex  map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	words := strings.Split(text, " ")
	result := []string{}

	for _, element := range words {
		element = strings.TrimSpace(element)
		if element != "" {
			result = append(result, element)
		}
	}

	return result
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if scanner.Scan() {
			input := cleanInput(scanner.Text())

			if len(input) == 0 {
				continue
			}

			command, ok := cfg.commands[input[0]]
			if !ok {
				color.Red("Unknown command")
				continue
			}

			arg := ""
			if len(input) > 1 {
				arg = input[1]
			}

			err := command.callback(cfg, arg)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
