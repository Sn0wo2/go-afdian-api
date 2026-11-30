package afdian

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"strings"
)

func (c *Client) AuthorizeURL(redirectURI, state string) string {
	q := url.Values{
		"response_type": {"code"},
		"scope":         {"basic"},
		"client_id":     {c.OAuthClientID},
		"redirect_uri":  {redirectURI},
	}

	if state != "" {
		q.Set("state", state)
	}

	return strings.TrimSuffix(strings.TrimRight(cmp.Or(c.BaseURL, defaultBaseURL), "/"), "/api") + "/oauth2/authorize?" + q.Encode()
}

func (c *Client) ExchangeToken(ctx context.Context, code, redirectURI string) (User, error) {
	return c.call[User](ctx, Request{
		Path:   "oauth2/access_token",
		Header: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
		Payload: []byte(url.Values{
			"grant_type":    {"authorization_code"},
			"client_id":     {c.OAuthClientID},
			"client_secret": {c.OAuthClientSecret},
			"code":          {code},
			"redirect_uri":  {redirectURI},
		}.Encode()),
	})
}
