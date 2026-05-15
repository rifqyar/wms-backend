// Package domain contains the OMS (Order Management System) domain enums.
package domain

// ---- Order Status (oms_sales_orders.order_status) ----------------------

type OrderStatus int16

const (
	OrderStatusDraft     OrderStatus = 0
	OrderStatusConfirmed OrderStatus = 1
	OrderStatusAllocated OrderStatus = 2
	OrderStatusPicking   OrderStatus = 3
	OrderStatusPacked    OrderStatus = 4
	OrderStatusShipped   OrderStatus = 5
	OrderStatusDelivered OrderStatus = 6
	OrderStatusCancelled OrderStatus = 7
	OrderStatusOnHold    OrderStatus = 8
	OrderStatusReturned  OrderStatus = 9
	OrderStatusPartial   OrderStatus = 10
)

// ---- Order Type --------------------------------------------------------

type OrderType int16

const (
	OrderTypeSales    OrderType = 1
	OrderTypePurchase OrderType = 2
	OrderTypeTransfer OrderType = 3
	OrderTypeReturn   OrderType = 4
)

// ---- PO Status ---------------------------------------------------------

type POStatus int16

const (
	POStatusDraft     POStatus = 0
	POStatusConfirmed POStatus = 1
	POStatusPartial   POStatus = 2
	POStatusReceiving POStatus = 2
	POStatusReceived  POStatus = 3
	POStatusFulfilled POStatus = 3
	POStatusCancelled POStatus = 4
)

// ---- Line Status -------------------------------------------------------

type LineStatus int16

const (
	LineStatusPending   LineStatus = 0
	LineStatusAllocated LineStatus = 1
	LineStatusPicked    LineStatus = 2
	LineStatusShipped   LineStatus = 3
	LineStatusCancelled LineStatus = 4
	LineStatusBackorder LineStatus = 5
)

// ---- Allocation Status -------------------------------------------------

type AllocationStatus int16

const (
	AllocationStatusPending   AllocationStatus = 0
	AllocationStatusAllocated AllocationStatus = 1
	AllocationStatusReleased  AllocationStatus = 2
	AllocationStatusCancelled AllocationStatus = 3
)

// ---- Allocation Strategy -----------------------------------------------

type AllocationStrategy int16

const (
	AllocationStrategyFEFO AllocationStrategy = 1
	AllocationStrategyFIFO AllocationStrategy = 2
	AllocationStrategyLIFO AllocationStrategy = 3
)

// ---- Shipment Status ---------------------------------------------------

type ShipmentStatus int16

const (
	ShipmentStatusPending   ShipmentStatus = 0
	ShipmentStatusPlanned   ShipmentStatus = 1
	ShipmentStatusShipped   ShipmentStatus = 2
	ShipmentStatusDelivered ShipmentStatus = 3
	ShipmentStatusCancelled ShipmentStatus = 4
)

// ---- Hold Type ---------------------------------------------------------

type HoldType int16

const (
	HoldTypeCredit    HoldType = 1
	HoldTypeFraud     HoldType = 2
	HoldTypeInventory HoldType = 3
	HoldTypeManual    HoldType = 4
)

// ---- Invoice / Payment Status -----------------------------------------

type InvoiceStatus int16

const (
	InvoiceStatusNone    InvoiceStatus = 0
	InvoiceStatusPending InvoiceStatus = 1
	InvoiceStatusIssued  InvoiceStatus = 2
	InvoiceStatusPaid    InvoiceStatus = 3
)

type PaymentStatus int16

const (
	PaymentStatusNone     PaymentStatus = 0
	PaymentStatusPending  PaymentStatus = 1
	PaymentStatusPaid     PaymentStatus = 2
	PaymentStatusRefunded PaymentStatus = 3
)

// ---- Return Status -----------------------------------------------------

type ReturnStatus int16

const (
	ReturnStatusDraft     ReturnStatus = 0
	ReturnStatusApproved  ReturnStatus = 1
	ReturnStatusReceived  ReturnStatus = 2
	ReturnStatusProcessed ReturnStatus = 3
	ReturnStatusRejected  ReturnStatus = 4
)

// ---- Return Condition --------------------------------------------------

type ReturnCondition int16

const (
	ReturnConditionGood    ReturnCondition = 1
	ReturnConditionDamaged ReturnCondition = 2
	ReturnConditionExpired ReturnCondition = 3
)

// ---- Priority Level ----------------------------------------------------

type PriorityLevel int16

const (
	PriorityUrgent PriorityLevel = 1
	PriorityHigh   PriorityLevel = 2
	PriorityNormal PriorityLevel = 3
	PriorityLow    PriorityLevel = 4
)
