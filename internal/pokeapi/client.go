package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/wkktoria/pokedexcli/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Minute)

const LocationAreaURL = "https://pokeapi.co/api/v2/location-area"
const LocationAreaURLPrefix = "https://pokeapi.co/api/v2/location-area/"
const PokemonURLPrefix = "https://pokeapi.co/api/v2/pokemon/"

func getJSON(url string, target any) error {
	val, ok := cache.Get(url)

	if ok {
		err := json.Unmarshal(val, target)
		if err != nil {
			return err
		}

		return nil
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	val, err = io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(val, target)
	if err != nil {
		return err
	}

	cache.Add(url, val)

	return nil
}
