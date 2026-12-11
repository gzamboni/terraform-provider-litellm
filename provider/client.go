package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrNotFound is returned by DoJSON when the API answers 404.
var ErrNotFound = errors.New("litellm: not found")

type LitellmClient struct {
	ApiToken          string            `tfsdk:"api_token"`
	ApiBaseURL        string            `tfsdk:"api_base_url"`
	JwtTokenEndpoint  string            `tfsdk:"jwt_token_endpoint"`
	JwtRequestHeader  map[string]string `tfsdk:"jwt_request_header"`
	JwtRequestPayload map[string]string `tfsdk:"jwt_request_payload"`
	JwtTokenAttribute string            `tfsdk:"jwt_token_attribute"`
}

func (c *LitellmClient) NewRequest(method string, url string, body io.Reader) (*http.Request, error) {
	request, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("Authorization", "Bearer "+c.ApiToken)
	return request, nil
}

// DoJSON sends in (nil = no body) as JSON to ApiBaseURL+path and decodes a 2xx body into out (nil = ignore).
func (c *LitellmClient) DoJSON(ctx context.Context, method, path string, in, out interface{}) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := c.NewRequest(method, c.ApiBaseURL+path, body)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req.WithContext(ctx))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("litellm: %s %s: status %d: %s", method, path, resp.StatusCode, data)
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}
