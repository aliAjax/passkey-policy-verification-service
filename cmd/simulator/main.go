package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type client struct {
	base  string
	token string
	http  *http.Client
}

func (c *client) call(method, path string, body any, target any) (int, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.base+path, reader)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if target != nil {
		if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
			return resp.StatusCode, err
		}
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
	}
	return resp.StatusCode, nil
}

func require(status, expected int, step string, response any) {
	if status != expected {
		fmt.Fprintf(os.Stderr, "%s failed: status=%d response=%v\n", step, status, response)
		os.Exit(1)
	}
	fmt.Printf("%s: status=%d\n", step, status)
}

func main() {
	base := flag.String("base", "http://127.0.0.1:28085", "service base URL")
	token := flag.String("token", "dev-token", "management token")
	flag.Parse()
	c := &client{base: strings.TrimSuffix(*base, "/"), token: *token, http: http.DefaultClient}

	rpBody := map[string]any{"tenant_id": "acme", "rp_id": "login.acme.test", "origins": []string{"https://login.acme.test"}, "display_name": "Acme Login"}
	var rpResponse map[string]any
	status, err := c.call(http.MethodPost, "/v1/rp-configs", rpBody, &rpResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusCreated, "create rp", rpResponse)

	options := map[string]any{"tenant_id": "acme", "user_id": "user-1", "user_name": "alice", "rp_id": "login.acme.test"}
	var registrationOptions map[string]any
	status, err = c.call(http.MethodPost, "/v1/registration/options", options, &registrationOptions)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusOK, "registration options", registrationOptions)
	registrationChallenge := registrationOptions["challenge"].(string)

	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	registration := map[string]any{
		"tenant_id": "acme", "user_id": "user-1", "challenge": registrationChallenge,
		"origin": "https://login.acme.test", "credential_id": "credential-1",
		"public_key": base64.RawURLEncoding.EncodeToString(publicKey), "device_name": "Laptop Passkey",
	}
	var registrationResponse map[string]any
	status, err = c.call(http.MethodPost, "/v1/registration/verify", registration, &registrationResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusCreated, "registration verify", registrationResponse)

	var replayResponse map[string]any
	status, err = c.call(http.MethodPost, "/v1/registration/verify", registration, &replayResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusBadRequest, "registration replay rejected", replayResponse)

	var authenticationOptions map[string]any
	status, err = c.call(http.MethodPost, "/v1/authentication/options", options, &authenticationOptions)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusOK, "authentication options", authenticationOptions)
	authenticationChallenge := authenticationOptions["challenge"].(string)
	clientData := "client-data-for-" + authenticationChallenge
	authenticatorData := "authenticator-data-for-login.acme.test"
	signature := ed25519.Sign(privateKey, []byte(clientData+authenticatorData))
	authentication := map[string]any{
		"tenant_id": "acme", "user_id": "user-1", "challenge": authenticationChallenge,
		"credential_id": "credential-1", "client_data": clientData,
		"authenticator_data": authenticatorData, "signature": base64.RawURLEncoding.EncodeToString(signature),
		"ip": "192.0.2.10", "user_agent": "webauthn-simulator/1.0",
	}
	var authenticationResponse map[string]any
	status, err = c.call(http.MethodPost, "/v1/authentication/verify", authentication, &authenticationResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusOK, "authentication verify", authenticationResponse)

	var revokeResponse map[string]any
	status, err = c.call(http.MethodPost, "/v1/credentials/acme/credential-1/revoke", nil, &revokeResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusOK, "credential revoke", revokeResponse)

	var auditResponse map[string]any
	status, err = c.call(http.MethodGet, "/v1/audit-events?tenant_id=acme", nil, &auditResponse)
	if err != nil {
		panic(err)
	}
	require(status, http.StatusOK, "audit events", auditResponse)
	fmt.Println("simulation completed")
}
