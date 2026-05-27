package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type locations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// ListLocations -
func (c *Client) ListLocations(pageURL *string) (locations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return locations{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return locations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return locations{}, err
	}

	locationsResp := locations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return locations{}, err
	}

	return locationsResp, nil
}
