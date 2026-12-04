// Package turnstile checks the tokens of Cloudflare Turnstile, a bot check for web forms.
package turnstile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/yama6a/gokit/v2/httpclient"
)

// VerifyURL is the siteverify endpoint of Cloudflare.
const VerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// ActionContact is the action that the widget of the form must set when the Verifier checks the host.
const ActionContact = "contact"

const maxAnswer = 64 << 10

type siteverifyResponse struct {
	Success    bool     `json:"success"`
	ErrorCodes []string `json:"error-codes"` //nolint:tagliatelle // Cloudflare spells the field in kebab-case
	Hostname   string   `json:"hostname"`
	Action     string   `json:"action"`
}

// Verifier checks tokens with Cloudflare.
type Verifier struct {
	client    *http.Client
	verifyURL string
	secret    string
	hostname  string
}

// New returns a Verifier. A token must come from the host hostname and the action ActionContact.
// An empty hostname turns off both comparisons, which a local run needs because the test secret key answers
// the host example.com and no action.
func New(hc *http.Client, verifyURL, secret, hostname string) *Verifier {
	return &Verifier{client: hc, verifyURL: verifyURL, secret: secret, hostname: hostname}
}

// Verify returns nil when Cloudflare accepts token. remoteIP may be empty. Cloudflare accepts a token once.
// It returns ErrNotConfigured without a secret, ErrFailed when Cloudflare rejects the token and ErrUnavailable
// when the check did not finish.
func (v *Verifier) Verify(ctx context.Context, token, remoteIP string) error {
	if v.secret == "" {
		return ErrNotConfigured
	}

	got, err := v.siteverify(ctx, token, remoteIP)
	if err != nil {
		return err
	}
	if !got.Success {
		return fmt.Errorf("%w: codes %v", ErrFailed, got.ErrorCodes)
	}
	if v.hostname != "" && (got.Hostname != v.hostname || got.Action != ActionContact) {
		return fmt.Errorf("%w: token for host %q and action %q", ErrFailed, got.Hostname, got.Action)
	}

	return nil
}

func (v *Verifier) siteverify(ctx context.Context, token, remoteIP string) (siteverifyResponse, error) {
	form := url.Values{"secret": {v.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return siteverifyResponse{}, fmt.Errorf("build siteverify request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	b, err := httpclient.Send(v.client, req, maxAnswer)
	if err != nil {
		return siteverifyResponse{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}

	var got siteverifyResponse
	if err := json.Unmarshal(b, &got); err != nil {
		return siteverifyResponse{}, fmt.Errorf("%w: decode answer: %w", ErrUnavailable, err)
	}
	return got, nil
}
