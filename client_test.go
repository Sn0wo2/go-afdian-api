package afdian

import (
	"crypto/md5" //nolint:gosec
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func mockClient(t *testing.T, content string, check func(req *http.Request)) *Client {
	t.Helper()

	return &Client{
		UserID:   "user123",
		APIToken: "token123",
		PreRequestHook: func(req *http.Request) (Response, error) {
			if check != nil {
				check(req)
			}

			return Response{Status: http.StatusOK, Content: []byte(content)}, nil
		},
	}
}

func TestNewClient(t *testing.T) {
	t.Parallel()

	if c := NewClient("user123", "token123"); c.UserID != "user123" || c.APIToken != "token123" {
		t.Errorf("unexpected client: %+v", c)
	}
}

func TestUserAgent(t *testing.T) {
	t.Parallel()

	if ua := userAgent(); !strings.HasPrefix(ua, "go-afdian-api/") {
		t.Errorf("unexpected user agent: %s", ua)
	}
}

func TestPost_URLBuilding(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		baseURL  string
		path     string
		expected string
	}{
		{"default baseURL", "", "open/ping", "https://afdian.com/api/open/ping"},
		{"baseURL with trailing slash", "https://ifdian.net/api/", "open/ping", "https://ifdian.net/api/open/ping"},
		{"baseURL without trailing slash", "https://afdian.com/api", "open/ping", "https://afdian.com/api/open/ping"},
		{"path with leading slash", "https://afdian.com/api/", "/open/ping", "https://afdian.com/api/open/ping"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got string

			c := mockClient(t, "", func(req *http.Request) { got = req.URL.String() })
			c.BaseURL = tt.baseURL

			if _, err := c.Post(t.Context(), Request{Path: tt.path}); err != nil {
				t.Fatalf("Post() returned unexpected error: %v", err)
			}

			if got != tt.expected {
				t.Errorf("Post() built URL = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestPost_Sign(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name   string
		params map[string]string
		want   string
	}{
		{"filters empty values", map[string]string{"page": "1", "per_page": "100", "user_id": "", "out_trade_no": "a,b"}, `{"out_trade_no":"a,b","page":"1","per_page":"100"}`},
		{"no params", map[string]string{"user_id": ""}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				header  http.Header
				payload []byte
			)

			if _, err := mockClient(t, "", func(req *http.Request) {
				header = req.Header

				var err error
				if payload, err = io.ReadAll(req.Body); err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}).Post(t.Context(), Request{Path: "open/test", Params: tt.params}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if ct, ua := header.Get("Content-Type"), header.Get("User-Agent"); ct != "application/json" || !strings.HasPrefix(ua, "go-afdian-api/") {
				t.Errorf("unexpected headers: %v", header)
			}

			if strings.Contains(string(payload), `"params"`) != (tt.want != "") {
				t.Errorf("unexpected params presence: %s", payload)
			}

			var body struct {
				UserID string `json:"user_id"`
				Params string `json:"params"`
				Ts     int64  `json:"ts"`
				Sign   string `json:"sign"`
			}
			if err := json.Unmarshal(payload, &body); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			sign := fmt.Sprintf("%x", md5.Sum(fmt.Appendf(nil, "token123params%sts%duser_iduser123", tt.want, body.Ts))) //nolint:gosec
			if body.UserID != "user123" || body.Params != tt.want || time.Since(time.Unix(body.Ts, 0)).Abs() > time.Minute || body.Sign != sign {
				t.Errorf("unexpected body: %s", payload)
			}
		})
	}
}

func TestPost_Transport(t *testing.T) {
	t.Parallel()

	c := &Client{
		UserAgent: "custom-agent",
		HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			if err != nil {
				return nil, err
			}

			if req.Method != http.MethodPost || req.URL.String() != "https://afdian.com/api/open/test" || string(body) != "raw" ||
				req.Header.Get("Content-Type") != "text/plain" || req.Header.Get("X-Custom") != "custom" || req.Header.Get("User-Agent") != "custom-agent" {
				t.Errorf("unexpected request: %s %s %v %s", req.Method, req.URL, req.Header, body)
			}

			return &http.Response{
				StatusCode: http.StatusTeapot,
				Header:     http.Header{"X-Test": {"1"}},
				Body:       io.NopCloser(strings.NewReader("content")),
			}, nil
		})},
	}

	resp, err := c.Post(t.Context(), Request{
		Path:    "open/test",
		Header:  http.Header{"Content-Type": {"text/plain"}, "X-Custom": {"custom"}},
		Payload: []byte("raw"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Status != http.StatusTeapot || resp.Header.Get("X-Test") != "1" || string(resp.Content) != "content" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestPost_Hooks(t *testing.T) {
	t.Parallel()

	errTest := errors.New("test error")

	t.Run("pre request hook error", func(t *testing.T) {
		t.Parallel()

		c := &Client{PreRequestHook: func(*http.Request) (Response, error) { return Response{}, errTest }}

		if _, err := c.Ping(t.Context()); !errors.Is(err, errTest) {
			t.Errorf("expected %v, got %v", errTest, err)
		}
	})

	t.Run("callback replaces transport error", func(t *testing.T) {
		t.Parallel()

		c := &Client{
			HTTPClient: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, errTest
			})},
			Callback: func(req *http.Request, _ Response, err error) (Response, error) {
				if req.URL.String() != "https://afdian.com/api/open/test" || !errors.Is(err, errTest) {
					t.Errorf("unexpected callback: %s %v", req.URL, err)
				}

				return Response{Status: http.StatusOK}, nil
			},
		}

		if resp, err := c.Post(t.Context(), Request{Path: "open/test"}); err != nil || resp.Status != http.StatusOK {
			t.Errorf("unexpected result: %+v %v", resp, err)
		}
	})

	t.Run("invalid base url", func(t *testing.T) {
		t.Parallel()

		if _, err := (&Client{BaseURL: "://invalid"}).Post(t.Context(), Request{}); err == nil {
			t.Error("expected error for invalid base url, got nil")
		}
	})
}
