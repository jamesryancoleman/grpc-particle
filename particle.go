package particle

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

const (
	ParticleScope = "particle"
	TokenKey      = "token"
)

var particleUriRe = regexp.MustCompile(`^https://api\.particle\.io/v1/devices/([^/]+)/([^/]+)$`)

func ParseUri(uri string) (string, string, error) {
	m := particleUriRe.FindStringSubmatch(uri)
	if m == nil {
		return "", "", fmt.Errorf("invalid particle URI: %q", uri)
	}
	return m[1], m[2], nil
}

func GetVariable(deviceID, label, token string) (any, error) {
	url := fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, label)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var payload struct {
		Result any `json:"result"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return payload.Result, nil
}

func buildFuncUrl(deviceID, function string) string {
	return fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, function)
}

func CallFunction(reqUrl, arg, token string) (int, error) {
	form := url.Values{}
	form.Set("arg", arg)

	req, err := http.NewRequest(http.MethodPost, reqUrl, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	var payload struct {
		ReturnValue int `json:"return_value"`
	}
	if err := json.Unmarshal(respBody, &payload); err != nil {
		return 0, err
	}
	return payload.ReturnValue, nil
}
