package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// ListLocations -
func (client *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if client.cache != nil {
		if cached, ok := client.cache.Get(url); ok {
			locationsResp := RespShallowLocations{}
			err := json.Unmarshal(cached, &locationsResp)
			if err != nil {
				return RespShallowLocations{}, err
			}
			return locationsResp, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}

	locationsResp := RespShallowLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	return locationsResp, nil
}
