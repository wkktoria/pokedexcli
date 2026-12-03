package pokeapi

type Pokemon struct {
	Name           string        `json:"name"`
	BaseExperience int           `json:"base_experience"`
	Height         int           `json:"height"`
	Weight         int           `json:"weight"`
	Stats          []PokemonStat `json:"stats"`
	Types          []PokemonType `json:"types"`
}

type PokemonStat struct {
	Value int `json:"base_stat"`
	Name  struct {
		Value string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Name struct {
		Value string `json:"name"`
	} `json:"type"`
}

type PokemonEncounter struct {
	Pokemon Pokemon `json:"pokemon"`
}

type LocationAreaEncounterResponse struct {
	PokemonEncounters []PokemonEncounter `json:"pokemon_encounters"`
}

func GetLocationAreaEncounters(areaName string) (LocationAreaEncounterResponse, error) {
	var response LocationAreaEncounterResponse
	err := getJSON(LocationAreaURLPrefix+areaName, &response)
	return response, err

}

func GetPokemon(name string) (Pokemon, error) {
	var response Pokemon
	err := getJSON(PokemonURLPrefix+name, &response)
	return response, err
}
