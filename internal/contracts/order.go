package contracts

import "time"

// AccountMarginMode is the MT5 account position-management mode.
type AccountMarginMode string

const (
	AccountMarginModeRetailNetting AccountMarginMode = "RETAIL_NETTING"
	AccountMarginModeExchange      AccountMarginMode = "EXCHANGE"
	AccountMarginModeRetailHedging AccountMarginMode = "RETAIL_HEDGING"
)

// IsNetting reports whether the MT5 margin mode maintains one net position per
// symbol. Exchange accounts use netting semantics too.
func (mode AccountMarginMode) IsNetting() bool {
	return mode == AccountMarginModeRetailNetting || mode == AccountMarginModeExchange
}

// IsValid reports whether mode is one of the MT5 account margin modes.
func (mode AccountMarginMode) IsValid() bool {
	return mode.IsNetting() || mode == AccountMarginModeRetailHedging
}

// OrderSide is the direction of an order, deal, or position.
type OrderSide string

const (
	OrderSideBuy  OrderSide = "BUY"
	OrderSideSell OrderSide = "SELL"
)

// OrderType identifies the execution instruction carried by an order.
type OrderType string

const (
	OrderTypeMarket          OrderType = "MARKET"
	OrderTypeBuy             OrderType = "BUY"
	OrderTypeSell            OrderType = "SELL"
	OrderTypeBuyLimit        OrderType = "BUY_LIMIT"
	OrderTypeSellLimit       OrderType = "SELL_LIMIT"
	OrderTypeBuyStop         OrderType = "BUY_STOP"
	OrderTypeSellStop        OrderType = "SELL_STOP"
	OrderTypeBuyStopLimit    OrderType = "BUY_STOP_LIMIT"
	OrderTypeSellStopLimit   OrderType = "SELL_STOP_LIMIT"
	OrderTypeCloseBy         OrderType = "CLOSE_BY"
	OrderTypeLimit           OrderType = "LIMIT"
	OrderTypeLimitMaker      OrderType = "LIMIT_MAKER"
	OrderTypeStopLoss        OrderType = "STOP_LOSS"
	OrderTypeStopLossLimit   OrderType = "STOP_LOSS_LIMIT"
	OrderTypeTakeProfit      OrderType = "TAKE_PROFIT"
	OrderTypeTakeProfitLimit OrderType = "TAKE_PROFIT_LIMIT"
)

// OrderStatus is the lifecycle state of an order, not a deal or position state.
type OrderStatus string

const (
	OrderStatusStarted         OrderStatus = "STARTED"
	OrderStatusNew             OrderStatus = "NEW"
	OrderStatusRequestAdd      OrderStatus = "REQUEST_ADD"
	OrderStatusRequestModify   OrderStatus = "REQUEST_MODIFY"
	OrderStatusRequestCancel   OrderStatus = "REQUEST_CANCEL"
	OrderStatusPlaced          OrderStatus = "PLACED"
	OrderStatusPartial         OrderStatus = "PARTIAL"
	OrderStatusPartiallyFilled OrderStatus = "PARTIALLY_FILLED"
	OrderStatusPendingCancel   OrderStatus = "PENDING_CANCEL"
	OrderStatusFilled          OrderStatus = "FILLED"
	OrderStatusCanceled        OrderStatus = "CANCELED"
	OrderStatusRejected        OrderStatus = "REJECTED"
	OrderStatusExpired         OrderStatus = "EXPIRED"
)

// Order is the normalized execution request/record consumed by execution and
// backtesting modules. Ticket and PositionID are MT5 identifiers when known.
// Quantity remains the legacy requested quantity for compatibility; the
// explicit volume fields distinguish requested, executed, and remaining units.
type Order struct {
	ID              int64
	Ticket          uint64
	PositionID      uint64
	PositionByID    uint64
	Symbol          string
	Side            OrderSide
	Type            OrderType
	Status          OrderStatus
	Quantity        float64
	RequestedVolume float64
	ExecutedVolume  float64
	RemainingVolume float64
	Price           float64
	StopLimitPrice  float64
	StopLoss        float64
	TakeProfit      float64
	Fee             float64
	Magic           uint64
	Comment         string
	Reason          string
	ExternalID      string
	FillingType     string
	TimeType        string
	ExpirationAt    time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	GroupID         *int64
}

// DealEntry describes how an execution deal changes a position.
type DealEntry string

const (
	DealEntryIn    DealEntry = "IN"
	DealEntryOut   DealEntry = "OUT"
	DealEntryInOut DealEntry = "INOUT"
	DealEntryOutBy DealEntry = "OUT_BY"
)

// DealReason identifies why the broker executed a deal.
type DealReason string

const (
	DealReasonClient          DealReason = "CLIENT"
	DealReasonMobile          DealReason = "MOBILE"
	DealReasonWeb             DealReason = "WEB"
	DealReasonExpert          DealReason = "EXPERT"
	DealReasonStopLoss        DealReason = "SL"
	DealReasonTakeProfit      DealReason = "TP"
	DealReasonStopOut         DealReason = "SO"
	DealReasonRollover        DealReason = "ROLLOVER"
	DealReasonVariationMargin DealReason = "VMARGIN"
	DealReasonSplit           DealReason = "SPLIT"
	DealReasonCorporateAction DealReason = "CORPORATE_ACTION"
)

// Deal is one broker execution. A single order may produce multiple deals;
// position identity and entry semantics therefore belong to the deal record.
// PositionByID is normalized from ORDER_POSITION_BY_ID on the linked order;
// it is not a standalone DEAL_* property.
type Deal struct {
	Ticket       uint64
	OrderTicket  uint64
	PositionID   uint64
	PositionByID uint64
	Symbol       string
	Side         OrderSide
	Entry        DealEntry
	Reason       DealReason
	Magic        uint64
	Comment      string
	ExternalID   string
	Volume       float64
	Price        float64
	Profit       float64
	Commission   float64
	Swap         float64
	Fee          float64
	ExecutedAt   time.Time
}

// Position is the current broker position snapshot. Identifier is the stable
// MT5 POSITION_IDENTIFIER; Ticket is the operational POSITION_TICKET and may
// change during a netting reversal.
type Position struct {
	Identifier uint64
	Ticket     uint64
	Symbol     string
	Side       OrderSide
	Volume     float64
	OpenPrice  float64
	StopLoss   float64
	TakeProfit float64
	Magic      uint64
	Reason     string
	Comment    string
	ExternalID string
	OpenedAt   time.Time
	UpdatedAt  time.Time
}
