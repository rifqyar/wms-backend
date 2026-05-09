// Package domain contains the master data domain models.
package domain

// ---- Field Type (ms_field_types) ---------------------------------------

type FieldType int16

const (
	FieldTypeText      FieldType = 1
	FieldTypeNumber    FieldType = 2
	FieldTypeDate      FieldType = 3
	FieldTypeDateTime  FieldType = 4
	FieldTypeBoolean   FieldType = 5
	FieldTypeSelect    FieldType = 6
	FieldTypeMulti     FieldType = 7
	FieldTypeFile      FieldType = 8
	FieldTypeLookup    FieldType = 9
)

// ---- Transaction Type (tx_transactions.transaction_type) ---------------

type TransactionType int16

const (
	TransactionTypeInbound    TransactionType = 1
	TransactionTypeOutbound   TransactionType = 2
	TransactionTypeAdjustment TransactionType = 3
	TransactionTypeTransfer   TransactionType = 4
	TransactionTypeCycleCount TransactionType = 5
)

// ---- Transaction Status ------------------------------------------------

type TransactionStatus int16

const (
	TransactionStatusDraft     TransactionStatus = 0
	TransactionStatusConfirmed TransactionStatus = 1
	TransactionStatusProcessed TransactionStatus = 2
	TransactionStatusCancelled TransactionStatus = 3
)

// ---- Module Type (modules_registry.module_type) ------------------------

type ModuleType int16

const (
	ModuleTypeCore       ModuleType = 1
	ModuleTypePlatform   ModuleType = 2
	ModuleTypeIntegration ModuleType = 3
)

// ---- Customer Type -----------------------------------------------------

type CustomerType int16

const (
	CustomerTypeRegular   CustomerType = 1
	CustomerTypeWholesale CustomerType = 2
	CustomerTypeRetail    CustomerType = 3
)

// ---- Tracking Type (ms_products.tracking_type) -------------------------

type TrackingType int16

const (
	TrackingNone   TrackingType = 0
	TrackingBatch  TrackingType = 1
	TrackingSerial TrackingType = 2
)

// ---- Inventory Strategy (ms_products.inventory_strategy) ---------------

type InventoryStrategy int16

const (
	StrategyFEFO InventoryStrategy = 1
	StrategyFIFO InventoryStrategy = 2
	StrategyLIFO InventoryStrategy = 3
)
