package pokeapi

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

func GetLocations(url string) (LocationAreaResponse, error) {
	var response LocationAreaResponse
	err := getJSON(url, &response)
	return response, err

}
