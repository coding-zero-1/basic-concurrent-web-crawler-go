package main

import (
	"io"
	"net/http"
	"strings"
)

func fetch(url string) (int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	wordCount := len(strings.Fields(string(body)))
	return wordCount, nil
}
