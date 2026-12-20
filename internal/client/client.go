// Copyright pkerspe 2026
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// CustomRoundTripper is a custom implementation of http.RoundTripper
// that adds the Authorization header with the JWT token.
type CustomRoundTripper struct {
	Transport http.RoundTripper
	Token     string
}

// RoundTrip executes an HTTP transaction with both supported authentication methods.
func (c *CustomRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
		req.AddCookie(&http.Cookie{Name: "databasus_session", Value: c.Token})
	}
	return c.Transport.RoundTrip(req)
}

type DatabasusClient struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
	Debug   bool
}

type ErrorDetails struct {
	ErrorCode    int
	ResponseBody string
	ErrorInst    error
}

func (e *ErrorDetails) Error() string { return e.ErrorInst.Error() }

func (e *ErrorDetails) IsNotFound() bool {
	return e.ErrorCode == 404 || strings.Contains(strings.ToLower(e.ResponseBody), "record not found")
}

func NewDatabasusClient(baseURL, token string, verifySsl bool) *DatabasusClient {
	transport := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: !verifySsl}}
	client := &http.Client{Transport: &CustomRoundTripper{Transport: transport, Token: token}}
	return &DatabasusClient{BaseURL: baseURL, Token: token, HTTP: client, Debug: os.Getenv("TF_DATABASUS_DEBUG") == "1"}
}

func GetJWT(baseURL, email, password string, verifySsl bool) (string, error) {
	body, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		return "", err
	}

	transport := http.DefaultTransport
	if !verifySsl {
		transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	}
	httpClient := &http.Client{Transport: &CustomRoundTripper{Transport: transport, Token: ""}}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/sessions", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("sign-in failed: status=%d body=%s", resp.StatusCode, string(responseBody))
	}

	var result struct {
		Outcome      string `json:"outcome"`
		Token        string `json:"token"`
		AccessToken  string `json:"accessToken"`
		SessionToken string `json:"sessionToken"`
		UserId       string `json:"userId"`
	}
	if err := json.Unmarshal(responseBody, &result); err != nil {
		return "", err
	}
	if result.Outcome != "" && result.Outcome != "COMPLETED" {
		return "", fmt.Errorf("sign-in requires an additional verification step: outcome=%s", result.Outcome)
	}

	token := result.Token
	if token == "" {
		token = result.AccessToken
	}
	if token == "" {
		token = result.SessionToken
	}
	if token == "" {
		for _, cookie := range resp.Cookies() {
			if cookie.Name == "databasus_session" {
				token = cookie.Value
				break
			}
		}
	}
	if token == "" {
		return "", fmt.Errorf("sign-in returned no session token")
	}
	return token, nil
}

func (c *DatabasusClient) doRequest(ctx context.Context, method, path string, body io.Reader, out interface{}) *ErrorDetails {
	var errorDetails ErrorDetails
	url := c.BaseURL + path
	var reqBodyBytes []byte
	if body != nil {
		var err error
		reqBodyBytes, err = io.ReadAll(body)
		if err != nil {
			errorDetails.ErrorInst = fmt.Errorf("failed to read request body: %w", err)
			return &errorDetails
		}
	}
	if c.Debug {
		fmt.Fprintf(os.Stderr, "[DATABASUS DEBUG] --> %s %s\n", method, url)
		if len(reqBodyBytes) > 0 {
			fmt.Fprintf(os.Stderr, "[DATABASUS DEBUG]     Request body: %s\n", string(reqBodyBytes))
		}
	}

	var reqReader io.Reader
	if len(reqBodyBytes) > 0 {
		reqReader = bytes.NewReader(reqBodyBytes)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reqReader)
	if err != nil {
		return &ErrorDetails{ErrorInst: fmt.Errorf("failed to create request: %w", err)}
	}
	if len(reqBodyBytes) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		errorDetails.ErrorInst = fmt.Errorf("request failed: %w", err)
		return &errorDetails
	}
	defer resp.Body.Close()

	respBodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		errorDetails.ErrorInst = fmt.Errorf("failed to read response body: %w", err)
		return &errorDetails
	}
	if c.Debug {
		fmt.Fprintf(os.Stderr, "[DATABASUS DEBUG] <-- %d %s\n", resp.StatusCode, url)
		if len(respBodyBytes) > 0 {
			fmt.Fprintf(os.Stderr, "[DATABASUS DEBUG]     Response body: %s\n", string(respBodyBytes))
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		errorDetails.ResponseBody = string(respBodyBytes)
		errorDetails.ErrorCode = resp.StatusCode
		errorDetails.ErrorInst = fmt.Errorf("API error: status=%d body=%s", resp.StatusCode, string(respBodyBytes))
		return &errorDetails
	}
	if out != nil && len(respBodyBytes) > 0 {
		if err := json.NewDecoder(bytes.NewReader(respBodyBytes)).Decode(out); err != nil {
			errorDetails.ErrorInst = fmt.Errorf("failed to decode response: %w", err)
			return &errorDetails
		}
	}
	return nil
}
