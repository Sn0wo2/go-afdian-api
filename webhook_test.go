package afdian

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

const webhookBody = `{"ec":200,"em":"ok","data":{"type":"order","order":{"out_trade_no":"202106232138371083454010626","plan_title":"\u6d4b\u8bd5webhook","user_private_id":"345357fe8374811eaacee52540025c377","user_id":"adf397fe8374811eaacee52540025c377","plan_id":"a45353328af911eb973052540025c377","title":"\u8d5e\u52a9 5 = 5.00 x 1 \u6708","month":1,"total_amount":"5.00","show_amount":"5.00","status":2,"remark":"","redeem_id":"","product_type":1,"discount":"0.00","sku_detail":[{"sku_id":"2172ea4e3a2311edbcaa52540025c377","count":2,"name":"sku1","album_id":"","pic":"","stock":"","post_id":""},{"sku_id":"2172ea4e3a2311edbcaa52540025c378","count":3,"name":"sku2","album_id":"","pic":"","stock":"","post_id":""}],"address_person":"","address_phone":"","address_address":""},"sign":"EIUrs8kvspg0MqLvpODkQqpyQLppXCNGPDe8+vvfER9VCzGImjvVJiPUd2UWaGP3A9sS\/Ov+hFGwHAdvrm4i9Bte3kNQvwAXcaZx2g06JsngEr4MCe+nn0JHm+mtK9np8N5gJ3DC3GAs6l88SmTnMeJ4no+bPexfqPTYAMWs26e0mexjyLY+8f5l9Zv9rQAz+i\/kVjtGNgXFQF34+hAmfOoSxlTJth41XMeVLHxi46kHb+tJNGkU4vLrnMftos2yMzHO+rDP10N7o7VNGMO37aCWfJ+uwKgcXBo0xVbPPAVxHZ+GtOnlEpasINnmoJW7maaoOpRX+IUIxd\/U4gTnxA=="}}`

func TestWebHookHandler(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		method  string
		body    io.Reader
		status  int
		reply   string
		wantErr bool
	}{
		{"invalid method", http.MethodGet, nil, http.StatusMethodNotAllowed, `{"ec":405,"em":"Method not allowed"}`, true},
		{"read body error", http.MethodPost, iotest.ErrReader(errors.New("read error")), http.StatusBadRequest, `{"ec":400,"em":"Bad request"}`, true},
		{"empty body", http.MethodPost, nil, http.StatusBadRequest, `{"ec":400,"em":"Bad request"}`, true},
		{"invalid json", http.MethodPost, strings.NewReader("invalid json"), http.StatusBadRequest, `{"ec":400,"em":"Bad request"}`, true},
		{"too large body", http.MethodPost, strings.NewReader(strings.Repeat(" ", 1<<20+1)), http.StatusBadRequest, `{"ec":400,"em":"Bad request"}`, true},
		{"invalid sign", http.MethodPost, strings.NewReader(`{"ec":200,"em":"ok","data":{"sign":"invalid"}}`), http.StatusOK, `{"ec":400,"em":"signature verification failed"}`, true},
		{"tampered order", http.MethodPost, strings.NewReader(strings.Replace(webhookBody, `"total_amount":"5.00"`, `"total_amount":"50.00"`, 1)), http.StatusOK, `{"ec":400,"em":"signature verification failed"}`, true},
		{"success", http.MethodPost, strings.NewReader(webhookBody), http.StatusOK, `{"ec":200,"em":"OK"}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			called := false
			req := httptest.NewRequest(tt.method, "/", tt.body)
			w := httptest.NewRecorder()

			WebHookHandler(func(r *http.Request, _ WebHook, err error) error {
				called = true

				if r != req || (err != nil) != tt.wantErr {
					t.Errorf("unexpected callback: %v", err)
				}

				return nil
			}).ServeHTTP(w, req)

			if !called || w.Code != tt.status || w.Header().Get("Content-Type") != "application/json" || w.Body.String() != tt.reply {
				t.Errorf("unexpected reply: called=%v %d %v %s", called, w.Code, w.Header(), w.Body)
			}
		})
	}
}

func TestWebHookHandler_Payload(t *testing.T) {
	t.Parallel()

	var (
		hook WebHook
		body []byte
	)

	WebHookHandler(func(r *http.Request, h WebHook, err error) error {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		hook = h

		body, err = io.ReadAll(r.Body)

		return err
	}).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/", strings.NewReader(webhookBody)))

	if string(body) != webhookBody {
		t.Errorf("request body not restored: %s", body)
	}

	if o := hook.Order; hook.Type != "order" || o.OutTradeNo != "202106232138371083454010626" || o.TotalAmount != "5.00" || o.ProductType != 1 ||
		len(o.SkuDetail) != 2 || o.SkuDetail[1].Count != 3 {
		t.Errorf("unexpected hook: %+v", hook)
	}
}

func TestWebHookHandler_Error(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()

	WebHookHandler(func(*http.Request, WebHook, error) error {
		return errors.New("handler error")
	}).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(webhookBody)))

	if w.Code != http.StatusInternalServerError || w.Body.String() != `{"ec":500,"em":"Internal server error"}` {
		t.Errorf("unexpected reply: %d %s", w.Code, w.Body)
	}
}
