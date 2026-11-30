package afdian

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestAuthorizeURL(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		baseURL string
		state   string
		want    string
		query   url.Values
	}{
		{"default", "", "state111", "https://afdian.com/oauth2/authorize", url.Values{
			"response_type": {"code"},
			"scope":         {"basic"},
			"client_id":     {"client123"},
			"redirect_uri":  {"https://example.com/callback"},
			"state":         {"state111"},
		}},
		{"custom base url without state", "https://ifdian.net/api", "", "https://ifdian.net/oauth2/authorize", url.Values{
			"response_type": {"code"},
			"scope":         {"basic"},
			"client_id":     {"client123"},
			"redirect_uri":  {"https://example.com/callback"},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &Client{BaseURL: tt.baseURL, OAuthClientID: "client123", OAuthClientSecret: "secret123"}

			u, err := url.Parse(c.AuthorizeURL("https://example.com/callback", tt.state))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got := u.Scheme + "://" + u.Host + u.Path; got != tt.want || u.Query().Encode() != tt.query.Encode() {
				t.Errorf("AuthorizeURL() = %s", u)
			}
		})
	}
}

func TestExchangeToken(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		c := &Client{OAuthClientID: "client123", OAuthClientSecret: "secret123", HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if err := req.ParseForm(); err != nil {
				return nil, err
			}

			if req.URL.String() != "https://afdian.com/api/oauth2/access_token" || req.Header.Get("Content-Type") != "application/x-www-form-urlencoded" ||
				req.PostForm.Encode() != "client_id=client123&client_secret=secret123&code=the-code&grant_type=authorization_code&redirect_uri=https%3A%2F%2Fexample.com%2Fcallback" {
				t.Errorf("unexpected request: %s %v %s", req.URL, req.Header, req.PostForm.Encode())
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"ec":200,"em":"ok","data":{"user_id":"adf397fe8374811eaacee52540025c377","user_private_id":"33","name":"SomeOne","avatar":"https://pic1.afdiancdn.com/user/avatar.png"}}`)),
			}, nil
		})}}

		user, err := c.ExchangeToken(t.Context(), "the-code", "https://example.com/callback")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if user != (User{UserID: "adf397fe8374811eaacee52540025c377", UserPrivateID: "33", Name: "SomeOne", Avatar: "https://pic1.afdiancdn.com/user/avatar.png"}) {
			t.Errorf("unexpected user: %+v", user)
		}
	})

	t.Run("api error", func(t *testing.T) {
		t.Parallel()

		_, err := mockClient(t, `{"ec":400,"em":"invalid code"}`, nil).ExchangeToken(t.Context(), "the-code", "https://example.com/callback")

		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.EC != http.StatusBadRequest || apiErr.EM != "invalid code" {
			t.Errorf("expected APIError, got %v", err)
		}
	})
}
