package contracts

import "time"

// OrderSide is the direction of an order or position.
type OrderSide string

const (
	OrderSideBuy  OrderSide = "BUY"
	OrderSideSell OrderSide = "SELL"
)

// OrderType identifies the execution instruction carried by an order.
type OrderType string

const (
	OrderTypeMarket          OrderType = "MARKET"
	OrderTypeLimit           OrderType = "LIMIT"
	OrderTypeLimitMaker      OrderType = "LIMIT_MAKER"
	OrderTypeStopLoss        OrderType = "STOP_LOSS"
	OrderTypeStopLossLimit   OrderType = "STOP_LOSS_LIMIT"
	OrderTypeTakeProfit      OrderType = "TAKE_PROFIT"
	OrderTypeTakeProfitLimit OrderType = "TAKE_PROFIT_LIMIT"
)

// OrderStatus is the lifecycle state of an order.
type OrderStatus string

const (
	OrderStatusNew      OrderStatus = "NEW"
	OrderStatusFilled   OrderStatus = "FILLED"
	OrderStatusCanceled OrderStatus = "CANCELED"
)

// Order is the normalized execution record consumed by execution and
// backtesting modules. Times are UTC instants; Quantity and Price are positive
// broker units and price units respectively.
type Order struct {
	ID        int64
	Symbol    string
	Side      OrderSide
	Type      OrderType
	Status    OrderStatus
	Quantity  float64
	Price     float64
	Fee       float64
	CreatedAt time.Time
	UpdatedAt time.Time
	GroupID   *int64
}
