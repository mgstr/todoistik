package apiclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// The session calls: what a Claude session that q opened may change, its
// changes, and its end (implementation.md, "The app as an MCP server"). Each
// one sends the folder the caller was started in, which is how the app knows
// which session is asking — the folder is the item's, and the item's grant is
// the permission. The client decides nothing: the scope check is the app's.

// Refusal is a change the app would not make, in the app's own sentence. It is
// an error of its own rather than "the app refused it: …", because the reader
// is a model and the sentence is already written for it: what was refused and
// what to do instead.
type Refusal struct{ Msg string }

func (r *Refusal) Error() string { return r.Msg }

// Session is the scope of the session started in folder, as text.
func (c *Client) Session(folder string) (string, error) {
	q := url.Values{"format": {"text"}, "folder": {folder}}
	req, err := http.NewRequest(http.MethodGet, c.base+"/api/session?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	return c.sessionCall(req)
}

// Edit sends a batch of changes from the session started in folder. changes
// is passed through as it came: the app reads it, and refuses it in words.
func (c *Client) Edit(folder string, changes json.RawMessage) (string, error) {
	body, err := json.Marshal(map[string]any{"folder": folder, "changes": changes})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, c.base+"/api/session/edit?format=text", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.sessionCall(req)
}

// EndSession ends the session started in folder, with its own note on what
// it did.
func (c *Client) EndSession(folder, summary string) (string, error) {
	body, err := json.Marshal(map[string]string{"folder": folder, "summary": summary})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, c.base+"/api/session/end?format=text", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.sessionCall(req)
}

func (c *Client) sessionCall(req *http.Request) (string, error) {
	payload, resp, err := c.do(req)
	if err != nil {
		return "", err
	}
	var answer struct {
		Error string `json:"error"`
	}
	json.Unmarshal(payload, &answer)
	if resp.StatusCode == http.StatusForbidden && strings.TrimSpace(answer.Error) != "" {
		return "", &Refusal{answer.Error}
	}
	if err := refused(resp, answer.Error, payload); err != nil {
		return "", err
	}
	return string(payload), nil
}

// IsRefusal reports whether err is the app declining a change, as opposed to
// the app not being there.
func IsRefusal(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}
