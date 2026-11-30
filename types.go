package afdian

type Page[T any] struct {
	List       []T `json:"list"`
	TotalCount int `json:"total_count"`
	TotalPage  int `json:"total_page"`
}

type Ping struct {
	UID     string `json:"uid"`
	Request struct {
		UserID string `json:"user_id"`
		Params string `json:"params"`
		Ts     int64  `json:"ts"`
		Sign   string `json:"sign"`
	} `json:"request"`
}

type Order struct {
	OutTradeNo     string `json:"out_trade_no"`
	CustomOrderID  string `json:"custom_order_id"` // Passed via purchase URL parameters
	UserID         string `json:"user_id"`         // Buyer
	UserPrivateID  string `json:"user_private_id"`
	UserName       string `json:"user_name"`
	PlanID         string `json:"plan_id"` // Empty for a custom amount
	PlanTitle      string `json:"plan_title"`
	Title          string `json:"title"`
	Month          int    `json:"month"`        // Number of months sponsored
	TotalAmount    string `json:"total_amount"` // Actual payment amount, 0.00 if a redeem code is used
	ShowAmount     string `json:"show_amount"`  // Display amount, pre-discount
	Status         int    `json:"status"`       // 2 for successful transaction, the only status pushed currently
	Remark         string `json:"remark"`
	RedeemID       string `json:"redeem_id"`
	ProductType    int    `json:"product_type"` // 0 for regular plan, 1 for product for sale
	Discount       string `json:"discount"`
	SkuDetail      []Sku  `json:"sku_detail"` // Present for a product for sale
	CreateTime     int64  `json:"create_time"`
	AddressPerson  string `json:"address_person"`  // Recipient's name
	AddressPhone   string `json:"address_phone"`   // Recipient's phone number
	AddressAddress string `json:"address_address"` // Recipient's address
}

type Sku struct {
	SkuID              string `json:"sku_id"`
	PlanID             string `json:"plan_id"`
	Name               string `json:"name"`
	Desc               string `json:"desc"`
	Pic                string `json:"pic"`
	Price              string `json:"price"`
	Stock              string `json:"stock"`
	Count              int    `json:"count"`
	AlbumID            string `json:"album_id"`
	PostID             string `json:"post_id"`
	ReplyContent       string `json:"reply_content"`
	ReplyRandomContent string `json:"reply_random_content"`
}

type Sponsor struct {
	SponsorPlans []Plan `json:"sponsor_plans"`
	CurrentPlan  Plan   `json:"current_plan"`   // Empty name means no plan
	AllSumAmount string `json:"all_sum_amount"` // Total sponsored amount, pre-discount
	FirstPayTime int64  `json:"first_pay_time"`
	CreateTime   int64  `json:"create_time"` // When the user first became a sponsor
	LastPayTime  int64  `json:"last_pay_time"`
	User         User   `json:"user"`
}

type Plan struct {
	PlanID              string `json:"plan_id"`
	UserID              string `json:"user_id"`
	Name                string `json:"name"`
	Desc                string `json:"desc"`
	Pic                 string `json:"pic"`
	Price               string `json:"price"`
	ShowPrice           string `json:"show_price"`
	Rank                int    `json:"rank"`
	RankType            int    `json:"rankType"`
	Status              int    `json:"status"`
	ProductType         int    `json:"product_type"` // 0 for subscription, 1 for product, 2 for bundle, 3 for custom, 4 for ticket
	PayMonth            int    `json:"pay_month"`    // 1 monthly, 3 quarterly, 12 yearly
	Independent         int    `json:"independent"`  // 0 non-independent, 1 independent
	Permanent           int    `json:"permanent"`    // 0 non-permanent, 1 permanent
	CanBuyHide          int    `json:"can_buy_hide"` // Whether a hidden plan can be purchased
	NeedAddress         int    `json:"need_address"`
	NeedInviteCode      bool   `json:"need_invite_code"`
	SaleLimitCount      int    `json:"sale_limit_count"`
	UpdateTime          int64  `json:"update_time"`
	ExpireTime          int64  `json:"expire_time"`
	ReplyContent        string `json:"reply_content"`
	ReplayRandomContent string `json:"replay_random_content"` // Field name follows the official doc ("replay")
	Skus                []Sku  `json:"skus"`                  // Absent for subscription plans
}

type User struct {
	UserID        string `json:"user_id"`
	UserPrivateID string `json:"user_private_id"`
	Name          string `json:"name"` // Nickname, not unique
	Avatar        string `json:"avatar"`
}

type RandomReply struct {
	OutTradeNo string `json:"out_trade_no"`
	Content    string `json:"content"`
}
