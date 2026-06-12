// Package domain contains the OMS (Order Management System) domain enums.
package domain

// ---- Order Status (oms_sales_orders.order_status) ----------------------

type OrderStatus int16

const (
	OrderStatusDraft              OrderStatus = 0
	OrderStatusSubmitted          OrderStatus = 1
	OrderStatusApproved           OrderStatus = 2
	OrderStatusAllocated          OrderStatus = 3
	OrderStatusPartiallyAllocated OrderStatus = 4
	OrderStatusPicking            OrderStatus = 5
	OrderStatusPacking            OrderStatus = 6
	OrderStatusShipped            OrderStatus = 7
	OrderStatusPartiallyShipped   OrderStatus = 8
	OrderStatusCompleted          OrderStatus = 9
	OrderStatusCancelled          OrderStatus = 10
	OrderStatusOnHold             OrderStatus = 11
	OrderStatusReturned           OrderStatus = 12
	OrderStatusDelivered          OrderStatus = 13
	OrderStatusPartiallyDelivered OrderStatus = 14
	OrderStatusBackordered        OrderStatus = 15

	// Backward-compatible aliases used by existing code paths.
	OrderStatusConfirmed = OrderStatusApproved
	OrderStatusPacked    = OrderStatusPacking
	OrderStatusPartial   = OrderStatusPartiallyAllocated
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
	POStatusSubmitted POStatus = 1
	POStatusApproved  POStatus = 2
	POStatusPartial   POStatus = 3
	POStatusReceiving POStatus = 3
	POStatusReceived  POStatus = 4
	POStatusFulfilled POStatus = 4
	POStatusCancelled POStatus = 5

	// Backward-compatible alias used by the existing confirm endpoint.
	POStatusConfirmed = POStatusApproved
)

// ---- Line Status -------------------------------------------------------

type LineStatus int16

const (
	LineStatusOpen               LineStatus = 0
	LineStatusAllocated          LineStatus = 1
	LineStatusPartiallyAllocated LineStatus = 2
	LineStatusBackordered        LineStatus = 3
	LineStatusPicked             LineStatus = 4
	LineStatusPacked             LineStatus = 5
	LineStatusShipped            LineStatus = 6
	LineStatusClosed             LineStatus = 7
	LineStatusCancelled          LineStatus = 8
	LineStatusOnHold             LineStatus = 9
	LineStatusPartiallyShipped   LineStatus = 10
	LineStatusPartiallyDelivered LineStatus = 11
	LineStatusDelivered          LineStatus = 12

	// Backward-compatible aliases used by existing code paths.
	LineStatusPending   = LineStatusOpen
	LineStatusBackorder = LineStatusBackordered
)

// ---- Approval Status ---------------------------------------------------

type ApprovalStatus int16

const (
	ApprovalStatusNotRequired ApprovalStatus = 0
	ApprovalStatusPending     ApprovalStatus = 1
	ApprovalStatusApproved    ApprovalStatus = 2
	ApprovalStatusRejected    ApprovalStatus = 3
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
	HoldTypeCredit          HoldType = 1
	HoldTypeFraud           HoldType = 2
	HoldTypeInventory       HoldType = 3
	HoldTypeManual          HoldType = 4
	HoldTypeCompliance      HoldType = 5
	HoldTypeCustomerService HoldType = 6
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
	PaymentStatusNone          PaymentStatus = 0
	PaymentStatusPending       PaymentStatus = 1
	PaymentStatusPaid          PaymentStatus = 2
	PaymentStatusRefunded      PaymentStatus = 3
	PaymentStatusPartiallyPaid PaymentStatus = 4
)

// ---- RMA Lifecycle Status -----------------------------------------------

type RMALifecycle int16

const (
	RMARequested        RMALifecycle = 0
	RMAPendingApproval  RMALifecycle = 1
	RMAApproved         RMALifecycle = 2
	RMAInTransit        RMALifecycle = 3
	RMAReceived         RMALifecycle = 4
	RMAInspection       RMALifecycle = 5
	RMAPartiallyAccepted RMALifecycle = 6
	RMAAccepted         RMALifecycle = 7
	RMARejected         RMALifecycle = 8
	RMACompleted        RMALifecycle = 9
	RMACancelled        RMALifecycle = 10
)

// Backward-compatible aliases.
const (
	ReturnStatusDraft     = RMALifecycle(RMARequested)
	ReturnStatusApproved  = RMALifecycle(RMAApproved)
	ReturnStatusReceived  = RMALifecycle(RMAReceived)
	ReturnStatusProcessed = RMALifecycle(RMAAccepted)
	ReturnStatusRejected  = RMALifecycle(RMARejected)
)

// ---- Return Type --------------------------------------------------------

type ReturnType int16

const (
	ReturnTypeCustomer       ReturnType = 1
	ReturnTypeSupplier       ReturnType = 2
	ReturnTypeWarranty       ReturnType = 3
	ReturnTypeDamaged        ReturnType = 4
	ReturnTypeWrongItem      ReturnType = 5
	ReturnTypeOverShipment   ReturnType = 6
)

// ---- Reason Code --------------------------------------------------------

type ReasonCode int16

const (
	ReasonCodeDamaged         ReasonCode = 1
	ReasonCodeWrongItem       ReasonCode = 2
	ReasonCodeDefective       ReasonCode = 3
	ReasonCodeExpired         ReasonCode = 4
	ReasonCodeOverShipment    ReasonCode = 5
	ReasonCodeCustomerRejected ReasonCode = 6
	ReasonCodeWarranty        ReasonCode = 7
	ReasonCodeOther           ReasonCode = 8
)

// ---- Disposition Code ---------------------------------------------------

type DispositionCode int16

const (
	DispositionRestock        DispositionCode = 1
	DispositionQuarantine     DispositionCode = 2
	DispositionScrap          DispositionCode = 3
	DispositionReturnToVendor DispositionCode = 4
	DispositionRepair         DispositionCode = 5
	DispositionRepackage      DispositionCode = 6
	DispositionReplacement     DispositionCode = 7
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
