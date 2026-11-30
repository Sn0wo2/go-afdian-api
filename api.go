package afdian

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	UpdateRandomReplyTypeAppend    = "append"
	UpdateRandomReplyTypeOverwrite = "overwrite"
)

type UpdatePlanReplyOptions struct {
	// PlanID is the subscription plan ID; mutually exclusive with SkuID.
	PlanID string
	// SkuID is the product SKU ID; mutually exclusive with PlanID.
	SkuID string
	// AutoReply overwrites the fixed auto reply when non-empty; empty means no update.
	AutoReply string
	// AutoRandomReply updates the random reply when non-empty; empty means no update.
	AutoRandomReply string
	// UpdateRandomReplyType is required when AutoRandomReply is set.
	UpdateRandomReplyType string
}

func (c *Client) Ping(ctx context.Context) (Ping, error) {
	return c.call[Ping](ctx, Request{Path: "open/ping", Params: map[string]string{"unix": strconv.FormatInt(time.Now().Unix(), 10)}})
}

func (c *Client) QueryOrder(ctx context.Context, page, perPage int, outTradeNos ...string) (Page[Order], error) {
	return c.call[Page[Order]](ctx, Request{Path: "open/query-order", Params: map[string]string{"page": strconv.Itoa(page), "per_page": strconv.Itoa(perPage), "out_trade_no": strings.Join(outTradeNos, ",")}})
}

func (c *Client) QuerySponsor(ctx context.Context, page, perPage int, userIDs ...string) (Page[Sponsor], error) {
	return c.call[Page[Sponsor]](ctx, Request{Path: "open/query-sponsor", Params: map[string]string{"page": strconv.Itoa(page), "per_page": strconv.Itoa(perPage), "user_id": strings.Join(userIDs, ",")}})
}

func (c *Client) QueryRandomReply(ctx context.Context, outTradeNo string, outTradeNos ...string) ([]RandomReply, error) {
	data, err := c.call[struct {
		List []RandomReply `json:"list"`
	}](ctx, Request{Path: "open/query-random-reply", Params: map[string]string{"out_trade_no": strings.Join(append([]string{outTradeNo}, outTradeNos...), ",")}})

	return data.List, err
}

func (c *Client) QueryPlan(ctx context.Context, planID string) (Plan, error) {
	data, err := c.call[struct {
		Plan Plan `json:"plan"`
	}](ctx, Request{Path: "open/query-plan", Params: map[string]string{"plan_id": planID}})

	return data.Plan, err
}

// SendMsg is rate limited to 10/s and 1000/h by afdian.
func (c *Client) SendMsg(ctx context.Context, recipient, content string) error {
	_, err := c.call[any](ctx, Request{Path: "open/send-msg", Params: map[string]string{"recipient": recipient, "content": content}})

	return err
}

func (c *Client) UpdatePlanReply(ctx context.Context, opts UpdatePlanReplyOptions) error {
	if (opts.PlanID == "") == (opts.SkuID == "") {
		return errors.New("exactly one of PlanID or SkuID must be set")
	}

	switch opts.UpdateRandomReplyType {
	case UpdateRandomReplyTypeAppend, UpdateRandomReplyTypeOverwrite:
	case "":
		if opts.AutoRandomReply != "" {
			return errors.New("UpdateRandomReplyType is required when AutoRandomReply is set")
		}
	default:
		return fmt.Errorf("invalid UpdateRandomReplyType: %q", opts.UpdateRandomReplyType)
	}

	_, err := c.call[any](ctx, Request{Path: "open/update-plan-reply", Params: map[string]string{
		"plan_id":                  opts.PlanID,
		"sku_id":                   opts.SkuID,
		"auto_reply":               opts.AutoReply,
		"auto_random_reply":        opts.AutoRandomReply,
		"update_random_reply_type": opts.UpdateRandomReplyType,
	}})

	return err
}

func (c *Client) call[T any](ctx context.Context, r Request) (T, error) {
	resp, err := c.Post(ctx, r)
	if err != nil {
		var zero T

		return zero, err
	}

	return resp.Decode[T]()
}
