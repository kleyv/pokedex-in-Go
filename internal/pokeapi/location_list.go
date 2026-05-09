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

	if val, ok := client.cache.Get(url); ok {
		locationsResp := RespShallowLocations{}
		err := json.Unmarshal(val, &locationsResp)
		if err != nil {
			return RespShallowLocations{}, err
		}

		return locationsResp, nil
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

	client.cache.Add(url, dat)
	return locationsResp, nil
}

// ListLocationArea
func (client *Client) GetLocationArea(areaName string) (RespLocationArea, error) {
	url := baseURL + "/location-area/" + areaName

	if val, ok := client.cache.Get(url); ok {
		locationAreaResp := RespLocationArea{}
		err := json.Unmarshal(val, &locationAreaResp)
		if err != nil {
			return RespLocationArea{}, err
		}
		return locationAreaResp, nil
	}

	resp, err := http.Get(url)
	if err != nil {
		return RespLocationArea{}, err
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationArea{}, err
	}
	locationAreaResp := RespLocationArea{}
	err = json.Unmarshal(data, &locationAreaResp)
	if err != nil {
		return RespLocationArea{}, err
	}

	client.cache.Add(url, data)
	return locationAreaResp, nil
}
