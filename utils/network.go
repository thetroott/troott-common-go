package utils

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func ConvertURLToBase64(url string) (string, error) {
	return URLToBase64(url, nil)
}

func MongoHostAndDB(uri string) (string, string) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return uri, "test"
	}

	host := parsed.Hostname()
	if host == "" {
		host = uri
	}

	dbName := strings.Trim(parsed.Path, "/")
	if dbName == "" {
		dbName = "test"
	}

	return host, dbName
}

func URLToBase64(url string, headers http.Header) (string, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	request.Header = headers.Clone()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("request failed with status %d", response.StatusCode)
	}
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	encoded := base64.StdEncoding.EncodeToString(payload)
	if contentType := response.Header.Get("Content-Type"); contentType != "" {
		return "data:" + contentType + ";base64," + encoded, nil
	}
	return encoded, nil
}
