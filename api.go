package main

import (
	"encoding/json"
	"io"
	"net/http"
)

func fetchAPOD(url string) (Data, error) {
	resp, err := http.Get(url)
	if err != nil {
		return Data{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Data{}, err
	}

	var respData Data
	err = json.Unmarshal(body, &respData)
	if err != nil {
		return Data{}, err
	}

	return respData, nil
}
