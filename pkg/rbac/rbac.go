// Package rbac provides the Role-Based Access Control engine for the WMS platform.
// It supports permission-based, warehouse-scoped, and tenant-scoped authorization.
package rbac

import "strings"

// Permission represents a fine-grained access right.
// Format: "module:action" e.g. "inventory:read", "orders:create"
type Permission string

// Action constants.
const (
	ActionRead    = "read"
	ActionCreate  = "create"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionApprove = "approve"
	ActionExecute = "execute"
)

// Enterprise action aliases used by document-scoped permissions.
const (
	ActionView        = "view"
	ActionAllocate    = "allocate"
	ActionCancel      = "cancel"
	ActionHold        = "hold"
	ActionReleaseHold = "release_hold"
)

// Module constants.
const (
	ModuleInventory      = "inventory"
	ModuleOMS            = "oms"
	ModuleWMS            = "wms"
	ModuleIAM            = "iam"
	ModuleForms          = "forms"
	ModuleWorkflow       = "workflow"
	ModuleRules          = "rules"
	ModuleTask           = "task"
	ModulePlatform       = "platform"
	ModuleAuditLog       = "auditlog"
	ModuleReports        = "reports"
	ModuleReporting      = "reporting"
	ModuleDocument       = "document"
	ModuleTMS            = "tms"
	ModuleCustomerPortal = "customer_portal"
	ModuleSupplierPortal = "supplier_portal"
	ModuleERP            = "erp"
)

// Enterprise document scopes.
const (
	ScopeSalesOrder    = "sales_order"
	ScopePurchaseOrder = "purchase_order"
	ScopeReturn        = "return"
	ScopeAllocation    = "allocation"
	ScopeApproval      = "approval"
	ScopeBilling       = "billing"
	ScopeControlTower  = "control_tower"
	ScopeAlerts        = "alerts"
	ScopeYard          = "yard"
	ScopeDock          = "dock"
	ScopeCarrier       = "carrier"
	ScopeAppointment   = "appointment"
)

// Enterprise OMS/WMS permissions. These are intentionally document-scoped so
// approvals, allocation, returns, sales, and purchasing can be separated.
const (
	PermissionSalesOrderView        Permission = "sales_order.view"
	PermissionSalesOrderCreate      Permission = "sales_order.create"
	PermissionSalesOrderUpdate      Permission = "sales_order.update"
	PermissionSalesOrderApprove     Permission = "sales_order.approve"
	PermissionSalesOrderAllocate    Permission = "sales_order.allocate"
	PermissionSalesOrderCancel      Permission = "sales_order.cancel"
	PermissionSalesOrderHold        Permission = "sales_order.hold"
	PermissionSalesOrderReleaseHold Permission = "sales_order.release_hold"

	PermissionPurchaseOrderView    Permission = "purchase_order.view"
	PermissionPurchaseOrderCreate  Permission = "purchase_order.create"
	PermissionPurchaseOrderUpdate  Permission = "purchase_order.update"
	PermissionPurchaseOrderApprove Permission = "purchase_order.approve"
	PermissionPurchaseOrderCancel  Permission = "purchase_order.cancel"

	PermissionReturnView    Permission = "return.view"
	PermissionReturnCreate  Permission = "return.create"
	PermissionReturnUpdate  Permission = "return.update"
	PermissionReturnApprove Permission = "return.approve"

	PermissionAllocationView    Permission = "allocation.view"
	PermissionAllocationExecute Permission = "allocation.execute"

	PermissionApprovalView    Permission = "approval.view"
	PermissionApprovalExecute Permission = "approval.execute"

	// Outbound WMS permissions — document-scoped for enterprise separation.
	PermissionOutboundView                  Permission = "outbound.view"
	PermissionOutboundCreate                Permission = "outbound.create"
	PermissionOutboundAllocate              Permission = "outbound.allocate"
	PermissionOutboundWaveGenerate          Permission = "outbound.wave.generate"
	PermissionOutboundWaveOptimize          Permission = "outbound.wave.optimize"
	PermissionOutboundWavePlan              Permission = "outbound.wave.plan"
	PermissionOutboundWaveRelease           Permission = "outbound.wave.release"
	PermissionOutboundWaveCancel            Permission = "outbound.wave.cancel"
	PermissionOutboundWaveSupervisorCancel  Permission = "outbound.wave.supervisor_cancel"
	PermissionOutboundShortPick             Permission = "outbound.short_pick"
	PermissionOutboundReplenishmentGenerate Permission = "outbound.replenishment.generate"
	PermissionOutboundPick                  Permission = "outbound.pick"
	PermissionOutboundPack                  Permission = "outbound.pack"
	PermissionOutboundDispatch              Permission = "outbound.dispatch"
	PermissionOutboundVAS                   Permission = "outbound.vas"
	PermissionOutboundVASWaive              Permission = "outbound.vas.waive"
	PermissionOutboundApprove               Permission = "outbound.approve"

	PermissionBillingARInvoiceView         Permission = "billing.ar_invoice.view"
	PermissionBillingARInvoiceEdit         Permission = "billing.ar_invoice.edit"
	PermissionBillingARInvoiceTaxEdit      Permission = "billing.ar_invoice.tax.edit"
	PermissionBillingARInvoiceDiscountEdit Permission = "billing.ar_invoice.discount.edit"
	PermissionBillingARInvoiceGenerate     Permission = "billing.ar_invoice.generate"
	PermissionBillingARInvoiceApprove      Permission = "billing.ar_invoice.approve"
	PermissionBillingARInvoiceCancel       Permission = "billing.ar_invoice.cancel"
	PermissionBillingARInvoiceMarkPaid     Permission = "billing.ar_invoice.mark_paid"
	PermissionBillingAPBillView            Permission = "billing.ap_bill.view"
	PermissionBillingAPBillCreate          Permission = "billing.ap_bill.create"
	PermissionBillingAPBillMatch           Permission = "billing.ap_bill.match"
	PermissionBillingAPBillApprove         Permission = "billing.ap_bill.approve"
	PermissionBillingAPBillReject          Permission = "billing.ap_bill.reject"
	PermissionBillingAPBillMarkPaid        Permission = "billing.ap_bill.mark_paid"
	PermissionBillingTaxRuleManage         Permission = "billing.tax_rule.manage"
	PermissionBillingDiscountRuleManage    Permission = "billing.discount_rule.manage"

	PermissionInventoryAdjustCreate  Permission = "inventory.adjust.create"
	PermissionInventoryAdjustApprove Permission = "inventory.adjust.approve"
	PermissionInventoryHoldCreate    Permission = "inventory.hold.create"
	PermissionInventoryHoldRelease   Permission = "inventory.hold.release"

	PermissionReportingFinancialARAgingView              Permission = "reporting.financial.ar_aging.view"
	PermissionReportingFinancialAPAgingView              Permission = "reporting.financial.ap_aging.view"
	PermissionReportingOperationalInventoryAgingView     Permission = "reporting.operational.inventory_aging.view"
	PermissionReportingOperationalWorkerProductivityView Permission = "reporting.operational.worker_productivity.view"
	PermissionReportingExport                            Permission = "reporting.export"

	PermissionDocumentGenerate       Permission = "document.generate"
	PermissionDocumentDownload       Permission = "document.download"
	PermissionDocumentTemplateManage Permission = "document.template.manage"

	PermissionControlTowerView Permission = "control_tower.view"

	PermissionAlertsView        Permission = "alerts.view"
	PermissionAlertsAcknowledge Permission = "alerts.acknowledge"
	PermissionAlertsResolve     Permission = "alerts.resolve"
	PermissionAlertsDismiss     Permission = "alerts.dismiss"

	PermissionFormsView          Permission = "forms.view"
	PermissionFormsCreate        Permission = "forms.create"
	PermissionFormsUpdate        Permission = "forms.update"
	PermissionFormsDelete        Permission = "forms.delete"
	PermissionFormsVersionManage Permission = "forms.version.manage"
	PermissionFormsActivate      Permission = "forms.activate"
	PermissionFormsSubmit        Permission = "forms.submit"

	PermissionERPView      Permission = "erp.view"
	PermissionERPConfigure Permission = "erp.configure"
	PermissionERPMapping   Permission = "erp.mapping"
	PermissionERPScheduler Permission = "erp.scheduler"
	PermissionERPRetry     Permission = "erp.retry"
	PermissionERPLogs      Permission = "erp.logs"
	PermissionERPHealth    Permission = "erp.health"

	PermissionIntegrationERPView            Permission = "integration.erp.view"
	PermissionIntegrationERPConfigure       Permission = "integration.erp.configure"
	PermissionIntegrationERPSync            Permission = "integration.erp.sync"
	PermissionIntegrationERPRetry           Permission = "integration.erp.retry"
	PermissionIntegrationERPReplay          Permission = "integration.erp.replay"
	PermissionIntegrationERPReconcile       Permission = "integration.erp.reconcile"
	PermissionIntegrationERPConflictResolve Permission = "integration.erp.conflict.resolve"
	PermissionIntegrationERPPayloadView     Permission = "integration.erp.payload.view"
	PermissionIntegrationERPHealthView      Permission = "integration.erp.health.view"

	PermissionYardView          Permission = "yard.view"
	PermissionYardManage        Permission = "yard.manage"
	PermissionYardCheckIn       Permission = "yard.checkin"
	PermissionYardCheckOut      Permission = "yard.checkout"
	PermissionDockView          Permission = "dock.view"
	PermissionDockAssign        Permission = "dock.assign"
	PermissionDockExecute       Permission = "dock.execute"
	PermissionCarrierManage     Permission = "carrier.manage"
	PermissionAppointmentManage Permission = "appointment.manage"

	PermissionCustomerPortalAccess     Permission = "customer_portal.access"
	PermissionCustomerPortalAdmin      Permission = "customer_portal.admin"
	PermissionCustomerDashboardView    Permission = "customer.dashboard.view"
	PermissionCustomerOrderView        Permission = "customer.order.view"
	PermissionCustomerShipmentView     Permission = "customer.shipment.view"
	PermissionCustomerInventoryView    Permission = "customer.inventory.view"
	PermissionCustomerInvoiceView      Permission = "customer.invoice.view"
	PermissionCustomerRMAView          Permission = "customer.rma.view"
	PermissionCustomerRMACreate        Permission = "customer.rma.create"
	PermissionCustomerDocumentDownload Permission = "customer.document.download"
	PermissionCustomerAlertView        Permission = "customer.alert.view"
	PermissionCustomerAnalyticsView    Permission = "customer.analytics.view"

	PermissionSupplierPortalAccess      Permission = "supplier_portal.access"
	PermissionSupplierPortalAdmin       Permission = "supplier_portal.admin"
	PermissionSupplierDashboardView     Permission = "supplier.dashboard.view"
	PermissionSupplierPurchaseOrderView Permission = "supplier.purchase_order.view"
	PermissionSupplierASNView           Permission = "supplier.asn.view"
	PermissionSupplierASNCreate         Permission = "supplier.asn.create"
	PermissionSupplierASNUpdate         Permission = "supplier.asn.update"
	PermissionSupplierASNSubmit         Permission = "supplier.asn.submit"
	PermissionSupplierReceivingView     Permission = "supplier.receiving.view"
	PermissionSupplierReturnView        Permission = "supplier.return.view"
	PermissionSupplierDocumentDownload  Permission = "supplier.document.download"
	PermissionSupplierPerformanceView   Permission = "supplier.performance.view"
	PermissionSupplierAlertView         Permission = "supplier.alert.view"

	// IAM Admin permissions — platform & tenant administration.
	PermissionIAMTenantManage       Permission = "iam:tenant.manage"
	PermissionIAMSubscriptionManage Permission = "iam:subscription.manage"
	PermissionIAMUserManage         Permission = "iam:user.manage"
	PermissionIAMRoleManage         Permission = "iam:role.manage"
	PermissionIAMWarehouseManage    Permission = "iam:warehouse.manage"
)

// Of constructs a Permission string from module and action.
func Of(module, action string) Permission {
	return Permission(module + ":" + action)
}

// ---- Principal ---------------------------------------------------------

// Principal carries the resolved identity for authorization decisions.
type Principal struct {
	UserID       string
	TenantID     string
	WarehouseIDs []string
	Roles        []string
	Permissions  []string
	PortalType   string
	CustomerID   string
	SupplierID   string
}

// HasPermission checks if the principal holds the specified permission.
// Supports wildcard: "inventory:*" grants all inventory actions.
func (p *Principal) HasPermission(perm Permission) bool {
	target := string(perm)
	for _, granted := range p.Permissions {
		if granted == "*" || granted == target {
			return true
		}
		if strings.HasSuffix(granted, ".*") && strings.HasPrefix(target, strings.TrimSuffix(granted, ".*")+".") {
			return true
		}
	}

	parts := strings.SplitN(string(perm), ":", 2)
	if len(parts) != 2 {
		return false
	}
	module, action := parts[0], parts[1]

	for _, granted := range p.Permissions {
		gParts := strings.SplitN(granted, ":", 2)
		if len(gParts) != 2 {
			continue
		}
		gModule, gAction := gParts[0], gParts[1]

		moduleMatch := gModule == "*" || gModule == module
		actionMatch := gAction == "*" || gAction == action
		if moduleMatch && actionMatch {
			return true
		}
	}
	return false
}

// HasRole checks if the principal holds the given role (case-insensitive).
func (p *Principal) HasRole(role string) bool {
	for _, r := range p.Roles {
		if strings.EqualFold(r, role) {
			return true
		}
	}
	return false
}

// HasWarehouseAccess checks if the principal has access to the specified warehouse.
func (p *Principal) HasWarehouseAccess(warehouseID string) bool {
	for _, wid := range p.WarehouseIDs {
		if wid == warehouseID || wid == "*" {
			return true
		}
	}
	return false
}

// HasTenantAccess verifies the principal belongs to the specified tenant.
func (p *Principal) HasTenantAccess(tenantID string) bool {
	return p.TenantID == tenantID
}

// IsSuperAdmin checks if the principal has any superadmin role variant.
func (p *Principal) IsSuperAdmin() bool {
	for _, r := range p.Roles {
		if strings.EqualFold(r, "superadmin") || strings.EqualFold(r, "super_admin") {
			return true
		}
	}
	return false
}

// ---- Checker -----------------------------------------------------------

// Checker provides authorization check helpers.
type Checker struct{}

// NewChecker creates a new Checker.
func NewChecker() *Checker { return &Checker{} }

// Authorize returns nil if the principal has the given permission, else ErrForbidden.
func (ch *Checker) Authorize(p *Principal, perm Permission) error {
	if p.IsSuperAdmin() {
		return nil
	}
	if !p.HasPermission(perm) {
		return errForbidden(string(perm))
	}
	return nil
}

// AuthorizeWarehouse returns nil if the principal has warehouse access.
func (ch *Checker) AuthorizeWarehouse(p *Principal, warehouseID string) error {
	if p.IsSuperAdmin() {
		return nil
	}
	if !p.HasWarehouseAccess(warehouseID) {
		return errForbidden("warehouse:" + warehouseID)
	}
	return nil
}

// errForbidden is a lightweight error — the full AppError is in pkg/errors.
func errForbidden(resource string) error {
	return &forbiddenError{resource: resource}
}

type forbiddenError struct{ resource string }

func (e *forbiddenError) Error() string {
	return "access denied to resource: " + e.resource
}
