package afdian

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"testing"
)

func sentParams(t *testing.T, req *http.Request) string {
	t.Helper()

	var body struct {
		Params string `json:"params"`
	}
	if err := json.UnmarshalRead(req.Body, &body); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	return body.Params
}

func TestResponse_Decode(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		resp    Response
		want    string
		wantErr bool
	}{
		{"data", Response{Status: http.StatusOK, Content: []byte(`{"ec":200,"em":"","data":{"uid":"user123"}}`)}, "user123", false},
		{"no data", Response{Status: http.StatusOK, Content: []byte(`{"ec":200,"em":""}`)}, "", false},
		{"null data", Response{Status: http.StatusOK, Content: []byte(`{"ec":200,"em":"","data":null}`)}, "", false},
		{"unexpected status", Response{Status: http.StatusBadGateway, Content: []byte(`{"ec":200}`)}, "", true},
		{"empty response", Response{Status: http.StatusOK}, "", true},
		{"invalid json", Response{Status: http.StatusOK, Content: []byte(`{"ec":200,"em":"ok","data":}`)}, "", true},
		{"invalid data", Response{Status: http.StatusOK, Content: []byte(`{"ec":200,"em":"ok","data":[]}`)}, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ping, err := tt.resp.Decode[Ping]()
			if (err != nil) != tt.wantErr || ping.UID != tt.want {
				t.Errorf("Decode() = %+v, %v", ping, err)
			}
		})
	}
}

func TestResponse_DecodeAPIError(t *testing.T) {
	t.Parallel()

	_, err := Response{Status: http.StatusOK, Content: []byte(`{"ec":400005,"em":"sign validation failed","data":{"explain":"sign"}}`)}.Decode[Ping]()

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.EC != ECSignValidationFail || apiErr.EM != "sign validation failed" || string(apiErr.Data) != `{"explain":"sign"}` {
		t.Fatalf("expected APIError, got %v", err)
	}

	if err.Error() != "afdian api error: ec=400005, em=sign validation failed" {
		t.Errorf("unexpected message: %s", err)
	}
}

func TestPing(t *testing.T) {
	t.Parallel()

	var params string

	ping, err := mockClient(t, `{"ec":200,"em":"pong","data":{"uid":"user123","request":{"user_id":"user123","params":"{\"unix\":\"1752932834\"}","ts":1752932834,"sign":"93b6b59e1d007c8b045dd86e8bad117b"},"page":null}}`, func(req *http.Request) {
		params = sentParams(t, req)
	}).Ping(t.Context())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ping.UID != "user123" || ping.Request.Ts != 1752932834 || ping.Request.Params != `{"unix":"1752932834"}` {
		t.Errorf("unexpected ping: %+v", ping)
	}

	var sent struct {
		Unix string `json:"unix"`
	}
	if err := json.Unmarshal([]byte(params), &sent); err != nil || sent.Unix == "" {
		t.Errorf("unexpected params: %s", params)
	}
}

func TestQueryOrder(t *testing.T) {
	t.Parallel()

	orders, err := mockClient(t, `{"ec":200,"em":"","data":{"list":[{"out_trade_no":"202106232138371083454010626","custom_order_id":"Steam12345","user_id":"adf397fe8374811eaacee52540025c377","plan_id":"a45353328af911eb973052540025c377","month":1,"total_amount":"5.00","show_amount":"5.00","status":2,"product_type":0,"discount":"0.00","sku_detail":[{"sku_id":"b082342c4aba11ebb5cb52540025c377","count":1,"name":"sku","album_id":"","pic":""}],"create_time":1624455517}],"total_count":167,"total_page":11}}`, func(req *http.Request) {
		if p := sentParams(t, req); p != `{"out_trade_no":"a,b","page":"1","per_page":"10"}` {
			t.Errorf("unexpected params: %s", p)
		}
	}).QueryOrder(t.Context(), 1, 10, "a", "b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if orders.TotalCount != 167 || orders.TotalPage != 11 || len(orders.List) != 1 {
		t.Fatalf("unexpected orders: %+v", orders)
	}

	if o := orders.List[0]; o.CustomOrderID != "Steam12345" || o.TotalAmount != "5.00" || o.Status != 2 || o.CreateTime != 1624455517 || len(o.SkuDetail) != 1 || o.SkuDetail[0].Count != 1 {
		t.Errorf("unexpected order: %+v", o)
	}
}

func TestQueryOrderError(t *testing.T) {
	t.Parallel()

	_, err := mockClient(t, `{"ec":400,"em":"error message from server"}`, nil).QueryOrder(t.Context(), 1, 10)

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.EC != http.StatusBadRequest || apiErr.EM != "error message from server" {
		t.Errorf("expected APIError, got %v", err)
	}
}

func TestQuerySponsor(t *testing.T) {
	t.Parallel()

	sponsors, err := mockClient(t, `{"ec":200,"em":"","data":{"total_count":1,"total_page":1,"list":[{"sponsor_plans":[{"plan_id":"p1","name":"plan","price":"5.00","rankType":1}],"current_plan":{"name":""},"all_sum_amount":"5.00","first_pay_time":1624455517,"user":{"user_id":"user456","name":"SomeOne","avatar":"https://pic1.afdiancdn.com/user/avatar.png"}}]}}`, func(req *http.Request) {
		if p := sentParams(t, req); p != `{"page":"1","per_page":"100","user_id":"user456"}` {
			t.Errorf("unexpected params: %s", p)
		}
	}).QuerySponsor(t.Context(), 1, 100, "user456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sponsors.TotalCount != 1 || len(sponsors.List) != 1 {
		t.Fatalf("unexpected sponsors: %+v", sponsors)
	}

	if s := sponsors.List[0]; len(s.SponsorPlans) != 1 || s.SponsorPlans[0].RankType != 1 || s.CurrentPlan.Name != "" || s.User.UserID != "user456" || s.FirstPayTime != 1624455517 {
		t.Errorf("unexpected sponsor: %+v", s)
	}
}

func TestQueryRandomReply(t *testing.T) {
	t.Parallel()

	replies, err := mockClient(t, `{"ec":200,"em":"success","data":{"list":[{"out_trade_no":"202505141538455397541020050","content":"999"}]}}`, func(req *http.Request) {
		if p := sentParams(t, req); p != `{"out_trade_no":"202505141538455397541020050,2"}` {
			t.Errorf("unexpected params: %s", p)
		}
	}).QueryRandomReply(t.Context(), "202505141538455397541020050", "2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(replies) != 1 || replies[0] != (RandomReply{OutTradeNo: "202505141538455397541020050", Content: "999"}) {
		t.Errorf("unexpected replies: %+v", replies)
	}
}

func TestQueryPlan(t *testing.T) {
	t.Parallel()

	plan, err := mockClient(t, `{"ec":200,"em":"","data":{"plan":{"plan_id":"p1","price":"5.00","product_type":1,"replay_random_content":"r","skus":[{"sku_id":"s1","stock":"10"}]}}}`, func(req *http.Request) {
		if p := sentParams(t, req); p != `{"plan_id":"p1"}` {
			t.Errorf("unexpected params: %s", p)
		}
	}).QueryPlan(t.Context(), "p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if plan.PlanID != "p1" || plan.ProductType != 1 || plan.ReplayRandomContent != "r" || len(plan.Skus) != 1 || plan.Skus[0].Stock != "10" {
		t.Errorf("unexpected plan: %+v", plan)
	}
}

func TestSendMsg(t *testing.T) {
	t.Parallel()

	err := mockClient(t, `{"ec":200,"em":"","data":{}}`, func(req *http.Request) {
		if p := sentParams(t, req); p != `{"content":"hello","recipient":"user456"}` {
			t.Errorf("unexpected params: %s", p)
		}
	}).SendMsg(t.Context(), "user456", "hello")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdatePlanReply(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		opts    UpdatePlanReplyOptions
		want    string
		wantErr bool
	}{
		{"plan", UpdatePlanReplyOptions{PlanID: "p1", AutoReply: "thanks"}, `{"auto_reply":"thanks","plan_id":"p1"}`, false},
		{"sku random reply", UpdatePlanReplyOptions{SkuID: "s1", AutoRandomReply: "r", UpdateRandomReplyType: UpdateRandomReplyTypeAppend}, `{"auto_random_reply":"r","sku_id":"s1","update_random_reply_type":"append"}`, false},
		{"missing id", UpdatePlanReplyOptions{AutoReply: "thanks"}, "", true},
		{"both ids", UpdatePlanReplyOptions{PlanID: "p1", SkuID: "s1"}, "", true},
		{"invalid type", UpdatePlanReplyOptions{PlanID: "p1", UpdateRandomReplyType: "invalid"}, "", true},
		{"missing type", UpdatePlanReplyOptions{PlanID: "p1", AutoRandomReply: "r"}, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var params string

			err := mockClient(t, `{"ec":200,"em":""}`, func(req *http.Request) { params = sentParams(t, req) }).UpdatePlanReply(t.Context(), tt.opts)
			if (err != nil) != tt.wantErr || params != tt.want {
				t.Errorf("UpdatePlanReply() = %v, params %s", err, params)
			}
		})
	}
}
