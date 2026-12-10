package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/oauth2/jwt"
)

// FCM invia con Firebase Cloud Messaging HTTP v1, autenticandosi con l'account di servizio del
// progetto Firebase (file JSON scaricato dalla console).
type FCM struct {
	client   *http.Client
	endpoint string
}

// NewFCM legge le credenziali dell'account di servizio.
func NewFCM(credentials []byte) (*FCM, error) {
	var sa struct {
		ProjectID   string `json:"project_id"`
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
		TokenURI    string `json:"token_uri"`
	}
	if err := json.Unmarshal(credentials, &sa); err != nil {
		return nil, fmt.Errorf("fcm: credenziali: %w", err)
	}
	if sa.ProjectID == "" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, errors.New("fcm: credenziali incomplete (project_id, client_email, private_key)")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	conf := &jwt.Config{
		Email: sa.ClientEmail, PrivateKey: []byte(sa.PrivateKey), TokenURL: sa.TokenURI,
		Scopes: []string{"https://www.googleapis.com/auth/firebase.messaging"},
	}
	client := conf.Client(context.Background()) // il token d'accesso si rinnova da solo
	client.Timeout = 10 * time.Second
	return &FCM{client: client, endpoint: "https://fcm.googleapis.com/v1/projects/" + sa.ProjectID + "/messages:send"}, nil
}

// NewFCMWith crea un FCM con client ed endpoint dati (per i test).
func NewFCMWith(client *http.Client, endpoint string) *FCM {
	return &FCM{client: client, endpoint: endpoint}
}

// Send implementa Pusher.
func (f *FCM) Send(ctx context.Context, m Message) error {
	data := map[string]string{"kind": m.Kind}
	for k, v := range m.Data {
		data[k] = v
	}
	body, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        m.Token,
		"notification": map[string]string{"title": m.Title, "body": m.Body},
		"data":         data,
		"android": map[string]any{
			"priority":     "high",
			"notification": map[string]string{"tag": m.Tag, "channel_id": channel(m.Kind)},
		},
	}})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return err // rete: si riprova
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}
	var e struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&e)
	code := e.Error.Status
	for _, d := range e.Error.Details {
		if d.ErrorCode != "" {
			code = d.ErrorCode
		}
	}
	switch {
	case code == "UNREGISTERED" || res.StatusCode == http.StatusNotFound:
		return ErrUnregistered
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return fmt.Errorf("fcm %d %s: %s", res.StatusCode, code, e.Error.Message)
	}
	return fmt.Errorf("%w: fcm %d %s: %s", ErrPermanent, res.StatusCode, code, e.Error.Message)
}

// channel è il canale Android (l'utente può silenziarli uno per uno dalle impostazioni).
func channel(kind string) string {
	switch pref[kind] {
	case "turns", "invites":
		return "turns"
	case "results":
		return "results"
	case "daily":
		return "daily"
	}
	return "social"
}
