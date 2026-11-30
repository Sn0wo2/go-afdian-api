package afdian

import (
	"bytes"
	"cmp"
	"context"
	"crypto/md5" //nolint:gosec
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"runtime/debug"
	"sync"
	"time"
)

const (
	ECParamsIncomplete   = 400001
	ECTimeExpired        = 400002
	ECInvalidJSON        = 400003
	ECNoValidTokenFound  = 400004
	ECSignValidationFail = 400005
)

const defaultBaseURL = "https://afdian.com/api/"

type Client struct {
	BaseURL           string
	UserAgent         string
	UserID            string
	APIToken          string
	OAuthClientID     string
	OAuthClientSecret string
	HTTPClient        *http.Client
	PreRequestHook    func(req *http.Request) (Response, error)
	Callback          func(req *http.Request, resp Response, err error) (Response, error)
}

func NewClient(userID, apiToken string) *Client {
	return &Client{UserID: userID, APIToken: apiToken}
}

func (c *Client) Post(ctx context.Context, r Request) (resp Response, err error) {
	u, err := url.Parse(cmp.Or(c.BaseURL, defaultBaseURL))
	if err != nil {
		return Response{}, err
	}

	if r.Payload == nil {
		params := maps.Clone(r.Params)
		maps.DeleteFunc(params, func(_, v string) bool { return v == "" })

		var encoded []byte

		if len(params) > 0 {
			if encoded, err = json.Marshal(params, json.Deterministic(true)); err != nil {
				return Response{}, err
			}
		}

		ts := time.Now().Unix()

		if r.Payload, err = json.Marshal(struct {
			UserID string `json:"user_id"`
			Params string `json:"params,omitempty"`
			Ts     int64  `json:"ts"`
			Sign   string `json:"sign"`
		}{
			UserID: c.UserID,
			Params: string(encoded),
			Ts:     ts,
			Sign:   fmt.Sprintf("%x", md5.Sum(fmt.Appendf(nil, "%sparams%sts%duser_id%s", c.APIToken, encoded, ts, c.UserID))), //nolint:gosec
		}); err != nil {
			return Response{}, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.JoinPath(r.Path).String(), bytes.NewReader(r.Payload))
	if err != nil {
		return Response{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", cmp.Or(c.UserAgent, userAgent()))
	maps.Copy(req.Header, r.Header)

	if c.PreRequestHook != nil {
		if resp, err = c.PreRequestHook(req); err != nil || resp.Status != 0 {
			return resp, err
		}
	}

	if c.Callback != nil {
		defer func() { resp, err = c.Callback(req, resp, err) }()
	}

	res, err := cmp.Or(c.HTTPClient, http.DefaultClient).Do(req)
	if err != nil {
		return Response{}, err
	}

	defer func() { _ = res.Body.Close() }()

	resp = Response{Header: res.Header, Status: res.StatusCode}
	resp.Content, err = io.ReadAll(res.Body)

	return resp, err
}

type Request struct {
	Path    string
	Params  map[string]string
	Header  http.Header
	Payload []byte
}

type Response struct {
	Header  http.Header
	Status  int
	Content []byte
}

func (r Response) Decode[T any]() (T, error) {
	var (
		data     T
		envelope APIError
	)

	if r.Status != http.StatusOK {
		return data, fmt.Errorf("unexpected status code: %d", r.Status)
	}

	if err := json.Unmarshal(r.Content, &envelope); err != nil {
		return data, err
	}

	if envelope.EC != http.StatusOK {
		return data, &envelope
	}

	if len(envelope.Data) == 0 {
		return data, nil
	}

	err := json.Unmarshal(envelope.Data, &data)

	return data, err
}

type APIError struct {
	EC   int            `json:"ec"`
	EM   string         `json:"em"`
	Data jsontext.Value `json:"data,omitzero"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("afdian api error: ec=%d, em=%s", e.EC, e.EM)
}

var userAgent = sync.OnceValue(func() string {
	version := "dev"

	if info, ok := debug.ReadBuildInfo(); ok {
		path := reflect.TypeFor[Client]().PkgPath()

		for _, m := range append(info.Deps, &info.Main) {
			if m.Path != path {
				continue
			}

			if m.Replace != nil {
				m = m.Replace
			}

			if m.Version != "" && m.Version != "(devel)" {
				version = m.Version
			}

			break
		}
	}

	return "go-afdian-api/" + version
})
