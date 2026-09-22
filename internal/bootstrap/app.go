// Package bootstrap wires together all application dependencies and
// starts the HTTP server and background workers. This is the composition root.
package bootstrap

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/rifqyar/wms-backend/configs"
	alertHTTP "github.com/rifqyar/wms-backend/internal/alerts/delivery/http"
	alertRepo "github.com/rifqyar/wms-backend/internal/alerts/repository"
	alertUC "github.com/rifqyar/wms-backend/internal/alerts/usecase"
	alertWorker "github.com/rifqyar/wms-backend/internal/alerts/worker"
	"github.com/rifqyar/wms-backend/internal/analytics"
	controlTowerHTTP "github.com/rifqyar/wms-backend/internal/controltower/delivery/http"
	controlTowerRepo "github.com/rifqyar/wms-backend/internal/controltower/repository"
	controlTowerUC "github.com/rifqyar/wms-backend/internal/controltower/usecase"
	customerPortalHTTP "github.com/rifqyar/wms-backend/internal/customerportal/delivery/http"
	customerPortalRepo "github.com/rifqyar/wms-backend/internal/customerportal/repository"
	customerPortalUC "github.com/rifqyar/wms-backend/internal/customerportal/usecase"
	"github.com/rifqyar/wms-backend/internal/infrastructure/cache"
	"github.com/rifqyar/wms-backend/internal/infrastructure/database"
	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"
	"github.com/rifqyar/wms-backend/internal/logviewer"

	documentHTTP "github.com/rifqyar/wms-backend/internal/document/delivery/http"
	documentRenderer "github.com/rifqyar/wms-backend/internal/document/renderer"
	documentRepo "github.com/rifqyar/wms-backend/internal/document/repository"
	documentStorage "github.com/rifqyar/wms-backend/internal/document/storage"
	documentUC "github.com/rifqyar/wms-backend/internal/document/usecase"
	erpHTTP "github.com/rifqyar/wms-backend/internal/erp/delivery/http"
	erpRepo "github.com/rifqyar/wms-backend/internal/erp/repository"
	erpUC "github.com/rifqyar/wms-backend/internal/erp/usecase"
	erpWorker "github.com/rifqyar/wms-backend/internal/erp/worker"

	dashboardHTTP "github.com/rifqyar/wms-backend/internal/dashboard/delivery/http"
	dashboardRepo "github.com/rifqyar/wms-backend/internal/dashboard/repository"
	dashboardUC "github.com/rifqyar/wms-backend/internal/dashboard/usecase"

	iamHTTP "github.com/rifqyar/wms-backend/internal/iam/delivery/http"
	iamRepo "github.com/rifqyar/wms-backend/internal/iam/repository"
	iamUC "github.com/rifqyar/wms-backend/internal/iam/usecase"

	analyticsHTTP "github.com/rifqyar/wms-backend/internal/analytics/delivery/http"
	analyticsRepo "github.com/rifqyar/wms-backend/internal/analytics/repository"
	analyticsUC "github.com/rifqyar/wms-backend/internal/analytics/usecase"

	reportingHTTP "github.com/rifqyar/wms-backend/internal/reporting/delivery/http"
	reportingRepo "github.com/rifqyar/wms-backend/internal/reporting/repository"
	reportingUC "github.com/rifqyar/wms-backend/internal/reporting/usecase"

	masterHTTP "github.com/rifqyar/wms-backend/internal/master/delivery/http"
	masterRepo "github.com/rifqyar/wms-backend/internal/master/repository"
	masterUC "github.com/rifqyar/wms-backend/internal/master/usecase"

	invHTTP "github.com/rifqyar/wms-backend/internal/inventory/delivery/http"
	invProjection "github.com/rifqyar/wms-backend/internal/inventory/projection"
	invRepo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	invUC "github.com/rifqyar/wms-backend/internal/inventory/usecase"
	invWorker "github.com/rifqyar/wms-backend/internal/inventory/worker"

	omsHTTP "github.com/rifqyar/wms-backend/internal/oms/delivery/http"
	omsRepo "github.com/rifqyar/wms-backend/internal/oms/repository"
	omsUC "github.com/rifqyar/wms-backend/internal/oms/usecase"

	supplierPortalHTTP "github.com/rifqyar/wms-backend/internal/supplierportal/delivery/http"
	supplierPortalRepo "github.com/rifqyar/wms-backend/internal/supplierportal/repository"
	supplierPortalUC "github.com/rifqyar/wms-backend/internal/supplierportal/usecase"
	taskWorker "github.com/rifqyar/wms-backend/internal/task/worker"
	tmsHTTP "github.com/rifqyar/wms-backend/internal/tms/delivery/http"
	tmsRepo "github.com/rifqyar/wms-backend/internal/tms/repository"
	tmsUC "github.com/rifqyar/wms-backend/internal/tms/usecase"
	wmsHTTP "github.com/rifqyar/wms-backend/internal/wms/delivery/http"
	wmsRepo "github.com/rifqyar/wms-backend/internal/wms/repository"
	wmsUC "github.com/rifqyar/wms-backend/internal/wms/usecase"

	formsHTTP "github.com/rifqyar/wms-backend/internal/forms/delivery/http"
	"github.com/rifqyar/wms-backend/internal/forms/repository"
	formsUC "github.com/rifqyar/wms-backend/internal/forms/usecase"
	"github.com/rifqyar/wms-backend/internal/projection"
	taskHTTP "github.com/rifqyar/wms-backend/internal/task/delivery/http"
	taskRepoPkg "github.com/rifqyar/wms-backend/internal/task/repository"
	taskUC "github.com/rifqyar/wms-backend/internal/task/usecase"

	"github.com/rifqyar/wms-backend/internal/observability"
	obsHTTP "github.com/rifqyar/wms-backend/internal/observability/delivery/http"
	obs_domain "github.com/rifqyar/wms-backend/internal/observability/domain"
	"github.com/rifqyar/wms-backend/internal/shared/event"
	"github.com/rifqyar/wms-backend/pkg/csrf"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
	"github.com/rifqyar/wms-backend/pkg/middleware"
)

// App encapsulates the entire application runtime.
type App struct {
	cfg        *configs.Config
	log        *zap.Logger
	httpServer *http.Server
	dbManager  *database.Manager
	redisCache cache.Cache
	workers    []Worker
}

// Worker is a background process managed by the application lifecycle.
type Worker interface {
	Run(ctx context.Context)
}

// New wires all dependencies and returns a ready-to-run App.
func New(cfg *configs.Config, log *zap.Logger) (*App, error) {
	// ---- Infrastructure ------------------------------------------------

	dbManager, err := database.NewManager(cfg.Databases, log)
	if err != nil {
		return nil, fmt.Errorf("database manager: %w", err)
	}
	if err := dbManager.RunMigrations(); err != nil {
		return nil, fmt.Errorf("run sql migrations: %w", err)
	}

	redisClient, err := cache.NewRedisClient(cfg.Redis, log)
	if err != nil {
		return nil, fmt.Errorf("redis: %w", err)
	}
	redisCache := cache.NewRedisCache(redisClient, log)

	// Transaction managers per database.
	coreTxManager := transaction.NewGormUnitOfWork(dbManager.Core())

	// Event dispatcher.
	eventBus := event.NewInProcessDispatcher(log)
	_ = eventBus

	// Outbox infrastructure.
	outboxRepo := outbox.NewOutboxRepository(dbManager.Core())
	outboxWorker := outbox.NewPublisherWorker(outboxRepo, log, 5*time.Second, 50)

	// ---- JWT & Security ------------------------------------------------

	jwtManager := jwtutil.NewManager(jwtutil.Config{
		AccessSecret:  cfg.JWT.AccessSecret,
		RefreshSecret: cfg.JWT.RefreshSecret,
		AccessExpiry:  cfg.JWT.AccessExpiry,
		RefreshExpiry: cfg.JWT.RefreshExpiry,
	})

	csrfManager := csrf.NewManager(
		cfg.CSRF.Secret,
		cfg.CSRF.TokenExpiry,
		cfg.IsProduction(),
	)
	_ = csrfManager

	// JWT auth middleware shared across all secured routes.
	authMw := middleware.Auth(jwtManager)

	// ---- IAM Module ----------------------------------------------------

	userRepo := iamRepo.NewUserRepository(dbManager.IAM())
	sessionRepo := iamRepo.NewSessionRepository(dbManager.IAM())
	credRepo := iamRepo.NewCredentialRepository(dbManager.IAM())
	warehouseAccessRepo := iamRepo.NewWarehouseAccessRepository(dbManager.IAM())
	portalAccountBindingRepo := iamRepo.NewPortalAccountBindingRepository(dbManager.IAM())
	roleRepo := iamRepo.NewRoleRepository(dbManager.IAM())
	tenantRepo := iamRepo.NewTenantRepository(dbManager.Core())
	iamWarehouseRepo := iamRepo.NewWarehouseRepository(dbManager.Core())
	orgTenantRepo := iamRepo.NewOrganizationTenantRepository(dbManager.IAM())

	loginUC := iamUC.NewLoginUseCase(userRepo, credRepo, warehouseAccessRepo, portalAccountBindingRepo, sessionRepo, jwtManager, log, cfg.JWT.RefreshExpiry)
	refreshUC := iamUC.NewRefreshTokenUseCase(sessionRepo, userRepo, warehouseAccessRepo, portalAccountBindingRepo, jwtManager, log, cfg.JWT.RefreshExpiry)
	logoutUC := iamUC.NewLogoutUseCase(sessionRepo, log)
	sessionUC := iamUC.NewSessionUseCase(sessionRepo, log)
	tenantUC := iamUC.NewTenantUseCase(tenantRepo, log)
	iamWarehouseUC := iamUC.NewWarehouseUseCase(iamWarehouseRepo, log)
	listTenantUsersUC := iamUC.NewListTenantUsersUseCase(userRepo)
	iamHandler := iamHTTP.NewHandler(loginUC, refreshUC, logoutUC, sessionUC, tenantUC, iamWarehouseUC, listTenantUsersUC)

	// ---- IAM Admin Module ---------------------------------------------
	adminTenantUC := iamUC.NewAdminTenantUseCase(orgTenantRepo, tenantRepo, log)
	adminUserUC := iamUC.NewAdminUserUseCase(userRepo, credRepo, roleRepo, warehouseAccessRepo, iamWarehouseRepo, log)
	adminRoleUC := iamUC.NewAdminRoleUseCase(roleRepo, log)
	adminWarehouseUC := iamUC.NewAdminWarehouseUseCase(iamWarehouseRepo, log)
	adminHandler := iamHTTP.NewAdminHandler(adminTenantUC, adminUserUC, adminRoleUC, adminWarehouseUC)

	// ---- Master Module -------------------------------------------------

	warehouseRepo := masterRepo.NewWarehouseRepository(dbManager.Core())
	referenceRepo := masterRepo.NewReferenceRepository(dbManager.Core())
	omsLookupRepo := omsRepo.NewMasterLookupRepository(dbManager.Core())
	getWarehousesUC := masterUC.NewGetWarehousesUseCase(warehouseRepo, log)
	referenceUC := masterUC.NewReferenceUseCase(referenceRepo, log)
	masterHandler := masterHTTP.NewHandler(getWarehousesUC, referenceUC)

	// ---- Inventory Module ----------------------------------------------

	stockRepo := invRepo.NewStockRepository(dbManager.Core())
	reservationRepo := invRepo.NewReservationRepository(dbManager.Core())
	movementRepo := invRepo.NewMovementRepository(dbManager.Core())

	getBalanceUC := invUC.NewGetBalanceUseCase(stockRepo)
	reserveStockUC := invUC.NewReserveStockUseCase(coreTxManager, stockRepo, reservationRepo, movementRepo, outboxRepo, omsLookupRepo, log)
	availabilityQueryUC := invUC.NewAvailabilityQueryUseCase(dbManager.Core())
	compensateUC := invUC.NewCompensateMovementUseCase(coreTxManager, stockRepo, movementRepo, log)
	listMovementsUC := invUC.NewListMovementsUseCase(movementRepo)
	cycleCountService := invUC.NewCycleCountService(coreTxManager, stockRepo, movementRepo, invRepo.NewCycleCountRepository(dbManager.Core()), outboxRepo, log)
	adjustmentService := invUC.NewStockAdjustmentService(coreTxManager, stockRepo, movementRepo, invRepo.NewAdjustmentRepository(dbManager.Core()), outboxRepo, log)
	holdService := invUC.NewInventoryHoldService(coreTxManager, stockRepo, movementRepo, invRepo.NewHoldRepository(dbManager.Core()), outboxRepo, log)
	invHandler := invHTTP.NewHandler(getBalanceUC, reserveStockUC, availabilityQueryUC, compensateUC, listMovementsUC, cycleCountService, adjustmentService, holdService, dbManager.Core())

	// Inventory workers.
	projUpdater := invProjection.NewStockSummaryUpdater(dbManager.Core(), log)
	projWorker := invWorker.NewProjectionWorker(stockRepo, projUpdater, log, 30*time.Second)
	expiryWorker := invWorker.NewReservationExpiryWorker(reservationRepo, stockRepo, log, 1*time.Minute)

	// Register CQRS Projection handler to Outbox Worker
	inventoryMovementProj := projection.NewInventoryMovementProjection(dbManager.Core(), log)
	outboxWorker.RegisterHandler("InventoryMovementCreated", inventoryMovementProj.Handle)

	availabilityProj := projection.NewAvailabilityProjectionUpdater(dbManager.Core(), log)
	outboxWorker.RegisterHandler("InventoryMovementCreated", availabilityProj.Handle)

	// Analytics Projections
	workerProdProj := projection.NewWorkerProductivityProjection(dbManager.Core(), log)
	outboxWorker.RegisterHandler("TaskCompleted", workerProdProj.Handle)

	binHeatmapProj := projection.NewBinHeatmapProjection(dbManager.Core(), log)
	outboxWorker.RegisterHandler("InventoryMovementCreated", binHeatmapProj.Handle)

	// Alert Center rule engine: event-driven handlers plus time-based scheduler.
	alertRepository := alertRepo.NewAlertRepository(dbManager.Core())
	alertEngine := alertUC.NewAlertEngine(dbManager.Core(), alertRepository, log, alertUC.DefaultRuleConfig())
	alertUseCase := alertUC.NewAlertUseCase(alertRepository)
	alertHandler := alertHTTP.NewHandler(alertUseCase)
	alertScheduler := alertWorker.NewScheduler(alertEngine, log, time.Minute)
	outboxWorker.RegisterHandler("InventoryMovementCreated", alertEngine.HandleInventoryMovement)
	outboxWorker.RegisterHandler("BackorderCreated", alertEngine.HandleBackorderCreated)
	outboxWorker.RegisterHandler("ShipmentDeliveryFailed", alertEngine.HandleShipmentDeliveryFailed)
	outboxWorker.RegisterHandler("TaskFailed", alertEngine.HandleTaskFailed)
	outboxWorker.RegisterDLQHandler(func(ctx context.Context, record *obs_domain.DeadLetterQueue) error {
		return alertEngine.HandleDLQMessage(ctx, record.ID, record.SourceSystem, record.Payload, record.ErrorMessage)
	})

	// Heavy Analytics Cron
	analyticsBatchWorker := analytics.NewAnalyticsBatchWorker(dbManager.Core(), log, 24*time.Hour) // Runs daily

	// ---- Document & Printing Center ------------------------------------
	documentRepository := documentRepo.NewRepository(dbManager.Core(), dbManager.Platform())
	documentService := documentUC.NewDocumentService(
		documentRepository,
		documentStorage.NewLocalStorage("./storage/documents"),
		documentRenderer.NewPDFRenderer(),
		outboxRepo,
		log,
	)

	// ---- ERP Integration Adapter Layer ---------------------------------
	erpRepository := erpRepo.NewRepository(dbManager.Core())
	erpService := erpUC.NewService(erpRepository, log)
	erpHandler := erpHTTP.NewHandler(erpService)
	erpSchedulerWorker := erpWorker.NewSchedulerWorker(erpService, log, time.Minute)
	erpRetryWorker := erpWorker.NewRetryWorker(erpService, log, time.Minute)
	erpEventConsumer := erpWorker.NewEventConsumer(erpService, log)
	outboxWorker.RegisterHandler("ReceivingCompleted", erpEventConsumer.HandleReceivingCompleted)
	outboxWorker.RegisterHandler("AvolexGoodsReceiptCompleted", erpEventConsumer.HandleReceivingCompleted)
	outboxWorker.RegisterHandler("AvolexPODConfirmed", erpEventConsumer.HandlePODConfirmed)

	// ---- OMS Module ----------------------------------------------------

	orderRepo := omsRepo.NewOrderRepository(dbManager.Core())
	billingRepo := omsRepo.NewBillingRepository(dbManager.Core())
	demandRepo := omsRepo.NewDemandRepository(dbManager.Core())
	getOrdersUC := omsUC.NewGetOrdersUseCase(orderRepo)
	getOrderByIDUC := omsUC.NewGetOrderByIDUseCase(orderRepo)
	createOrderUC := omsUC.NewCreateSalesOrderUseCase(coreTxManager, orderRepo, omsLookupRepo, log)
	updateOrderUC := omsUC.NewUpdateSalesOrderUseCase(coreTxManager, orderRepo, omsLookupRepo, log)
	orderWorkflowUC := omsUC.NewSalesOrderWorkflowUseCase(coreTxManager, orderRepo, log)
	allocateOrderUC := omsUC.NewAllocateSalesOrderUseCase(coreTxManager, orderRepo, omsLookupRepo, log)
	intercompanyConsumer := omsUC.NewIntercompanyPurchaseOrderConsumer(coreTxManager, orderRepo, omsLookupRepo, log)
	getPurchaseOrdersUC := omsUC.NewGetPurchaseOrdersUseCase(orderRepo)
	getPurchaseOrderByIDUC := omsUC.NewGetPurchaseOrderByIDUseCase(orderRepo)
	createPurchaseOrderUC := omsUC.NewCreatePurchaseOrderUseCase(coreTxManager, orderRepo, log)
	confirmPurchaseOrderUC := omsUC.NewConfirmPurchaseOrderUseCase(coreTxManager, orderRepo, log)
	listAllocationsUC := omsUC.NewListAllocationsUseCase(orderRepo)
	listStatusHistoryUC := omsUC.NewListOrderStatusHistoryUseCase(orderRepo)
	listReturnOrdersUC := omsUC.NewListReturnOrdersUseCase(orderRepo)
	getReturnOrderByIDUC := omsUC.NewGetReturnOrderByIDUseCase(orderRepo)
	createRMAUC := omsUC.NewCreateRMAUseCase(coreTxManager, orderRepo, log)
	approveRMAUC := omsUC.NewApproveRMAUseCase(coreTxManager, orderRepo, log)
	rejectRMAUC := omsUC.NewRejectRMAUseCase(coreTxManager, orderRepo, log)
	cancelRMAUC := omsUC.NewCancelRMAUseCase(coreTxManager, orderRepo, log)
	receiveRMAUC := omsUC.NewReceiveRMAUseCase(coreTxManager, orderRepo, log)
	inspectRMAUC := omsUC.NewInspectRMAUseCase(coreTxManager, orderRepo, log)
	applyDispositionUC := omsUC.NewApplyDispositionUseCase(coreTxManager, orderRepo, invRepo.NewStockRepository(dbManager.Core()), invRepo.NewMovementRepository(dbManager.Core()), log)
	billingUC := omsUC.NewBillingUseCase(coreTxManager, billingRepo, log).WithDocumentService(documentService)
	generateCreditMemoUC := omsUC.NewGenerateCreditMemoFromRMAUseCase(coreTxManager, orderRepo, billingRepo, log)
	creditMemoStatusUC := omsUC.NewCreditMemoStatusUpdateUseCase(coreTxManager, billingRepo, log)
	getCreditMemoUC := omsUC.NewGetCreditMemoUseCase(billingRepo)
	generateReplacementSOUC := omsUC.NewGenerateReplacementSOUseCase(coreTxManager, orderRepo, omsLookupRepo, log)
	submitRMAForApprovalUC := omsUC.NewSubmitRMAForApprovalUseCase(coreTxManager, orderRepo, log)
	shipRMAUC := omsUC.NewShipRMAUseCase(coreTxManager, orderRepo, log)
	addRMANoteUC := omsUC.NewAddRMANoteUseCase(coreTxManager, orderRepo, log)
	listRMANotesUC := omsUC.NewListRMANotesUseCase(orderRepo)
	listRMAStatusHistoryUC := omsUC.NewListRMAStatusHistoryUseCase(orderRepo)
	demandQueryUC := omsUC.NewDemandQueryUseCase(demandRepo)
	omsHandler := omsHTTP.NewHandler(
		getOrdersUC,
		getOrderByIDUC,
		createOrderUC,
		updateOrderUC,
		orderWorkflowUC,
		allocateOrderUC,
		getPurchaseOrdersUC,
		getPurchaseOrderByIDUC,
		createPurchaseOrderUC,
		confirmPurchaseOrderUC,
		listAllocationsUC,
		listStatusHistoryUC,
		listReturnOrdersUC,
		getReturnOrderByIDUC,
		createRMAUC,
		approveRMAUC,
		rejectRMAUC,
		cancelRMAUC,
		receiveRMAUC,
		inspectRMAUC,
		applyDispositionUC,
		billingUC,
		generateCreditMemoUC,
		creditMemoStatusUC,
		getCreditMemoUC,
		generateReplacementSOUC,
		submitRMAForApprovalUC,
		shipRMAUC,
		addRMANoteUC,
		listRMANotesUC,
		listRMAStatusHistoryUC,
	)

	// ---- TMS / Yard Management Module ----------------------------------

	tmsRepository := tmsRepo.NewRepository(dbManager.Core())
	tmsService := tmsUC.NewService(coreTxManager, tmsRepository, log)
	tmsHandler := tmsHTTP.NewHandler(tmsService)

	// ---- WMS Module ----------------------------------------------------

	inboundRepo := wmsRepo.NewInboundRepository(dbManager.Core())
	asnRepo := wmsRepo.NewASNRepository(dbManager.Core())
	dockAptRepo := wmsRepo.NewDockAppointmentRepository(dbManager.Core())
	truckCheckinRepo := wmsRepo.NewTruckCheckinRepository(dbManager.Core())
	receivingRepo := wmsRepo.NewReceivingRepository(dbManager.Core())
	putawayRepo := wmsRepo.NewPutawayRepository(dbManager.Core())
	crossDockRepo := wmsRepo.NewCrossDockRepository(dbManager.Core())
	putawayExceptionRepo := wmsRepo.NewPutawayExceptionRepository(dbManager.Core())
	vasRepo := wmsRepo.NewVASRepository(dbManager.Core())
	slottingRepo := wmsRepo.NewSlottingRepository(dbManager.Core())

	taskRepo := taskRepoPkg.NewTaskRepository(dbManager.Core())
	formRepo := repository.NewFormRepository(dbManager.Core())
	formService := formsUC.NewFormService(formRepo, coreTxManager, log)
	formHandler := formsHTTP.NewHandler(formService)

	// Batch 1 usecases
	getInboundUC := wmsUC.NewGetInboundUseCase(inboundRepo)
	getInboundByIDUC := wmsUC.NewGetInboundByIDUseCase(inboundRepo)
	createInboundUC := wmsUC.NewCreateInboundUseCase(coreTxManager, inboundRepo, orderRepo, log)
	updateInboundUC := wmsUC.NewUpdateInboundUseCase(coreTxManager, inboundRepo, log)
	releaseInboundUC := wmsUC.NewReleaseInboundUseCase(coreTxManager, inboundRepo, log)
	arriveInboundUC := wmsUC.NewMarkInboundArrivedUseCase(coreTxManager, inboundRepo, log)
	cancelInboundUC := wmsUC.NewCancelInboundUseCase(coreTxManager, inboundRepo, log)

	// Batch 3 usecases
	baseReceiving := wmsUC.BaseReceivingUseCase{
		InboundRepo:   inboundRepo,
		ReceivingRepo: receivingRepo,
		TaskRepo:      taskRepo,
		FormRepo:      formRepo,
		MovementRepo:  movementRepo,
		OrderRepo:     orderRepo,
		ProductLookup: omsLookupRepo,
		DockAptRepo:   dockAptRepo,
		OutboxRepo:    outboxRepo,
		Uow:           coreTxManager,
		Log:           log,
	}
	startReceivingUC := wmsUC.NewStartReceivingUseCase(baseReceiving)
	scanReceivingUC := wmsUC.NewScanReceivingUseCase(baseReceiving)
	confirmReceivingUC := wmsUC.NewConfirmReceivingUseCase(baseReceiving)
	listReceivingTasksUC := wmsUC.NewListReceivingTasksUseCase(baseReceiving)

	baseQC := wmsUC.BaseQCUseCase{
		InboundRepo:   inboundRepo,
		ReceivingRepo: receivingRepo,
		MovementRepo:  movementRepo,
		TaskRepo:      taskRepo,
		OutboxRepo:    outboxRepo,
		Uow:           coreTxManager,
		Log:           log,
	}
	startQCUC := wmsUC.NewStartQCUseCase(baseQC)
	passQCUC := wmsUC.NewPassQCUseCase(baseQC)
	failQCUC := wmsUC.NewFailQCUseCase(baseQC)
	rejectQCUC := wmsUC.NewRejectQCUseCase(baseQC)

	ruleEngine := wmsUC.NewPutawayRuleEngine(dbManager.Core(), slottingRepo)
	basePutaway := wmsUC.BasePutawayUseCase{
		InboundRepo:   inboundRepo,
		ReceivingRepo: receivingRepo,
		PutawayRepo:   putawayRepo,
		MovementRepo:  movementRepo,
		TaskRepo:      taskRepo,
		ProductLookup: omsLookupRepo,
		OutboxRepo:    outboxRepo,
		RuleEngine:    ruleEngine,
		Uow:           coreTxManager,
		Log:           log,
	}

	generatePutawayUC := wmsUC.NewGeneratePutawayUseCase(basePutaway)
	startPutawayUC := wmsUC.NewStartPutawayUseCase(basePutaway)
	confirmPutawayUC := wmsUC.NewConfirmPutawayUseCase(basePutaway)
	listPutawayTasksUC := wmsUC.NewListPutawayTasksUseCase(basePutaway)

	// Batch 2 usecases
	createASNUC := wmsUC.NewCreateASNUseCase(coreTxManager, asnRepo, inboundRepo, log)
	listASNUC := wmsUC.NewListASNUseCase(asnRepo)
	createDockAptUC := wmsUC.NewCreateDockAppointmentUseCase(coreTxManager, dockAptRepo, log)
	listDockAptsUC := wmsUC.NewListDockAppointmentsUseCase(dockAptRepo)
	listDocksUC := wmsUC.NewListDocksUseCase(dockAptRepo)
	truckCheckinUC := wmsUC.NewTruckCheckinUseCase(coreTxManager, truckCheckinRepo, dockAptRepo, log)
	truckArrivalUC := wmsUC.NewTruckArrivalUseCase(coreTxManager, inboundRepo, truckCheckinRepo, log)

	// Batch 9 usecases (Cross-Docking)
	baseCrossDock := wmsUC.BaseCrossDockUseCase{
		InboundRepo:   inboundRepo,
		CrossDockRepo: crossDockRepo,
		MovementRepo:  movementRepo,
		TaskRepo:      taskRepo,
		OutboxRepo:    outboxRepo,
		DemandService: demandQueryUC,
		Uow:           coreTxManager,
		Log:           log,
	}
	evaluateCrossDockUC := wmsUC.NewEvaluateCrossDockUseCase(baseCrossDock)
	executeCrossDockUC := wmsUC.NewExecuteCrossDockUseCase(baseCrossDock)

	// Batch 10 usecases (Putaway Exceptions)
	basePutawayException := wmsUC.BasePutawayExceptionUseCase{
		PutawayRepo:   putawayRepo,
		ExceptionRepo: putawayExceptionRepo,
		TaskRepo:      taskRepo,
		RuleEngine:    ruleEngine,
		OutboxRepo:    outboxRepo,
		Uow:           coreTxManager,
		Log:           log,
	}
	reportBinDeniedUC := wmsUC.NewReportBinDeniedUseCase(basePutawayException)
	recalculatePutawayUC := wmsUC.NewRecalculatePutawayUseCase(basePutawayException)
	getAlternativeBinsUC := wmsUC.NewGetAlternativeBinsUseCase(basePutawayException)

	outboundRepo := wmsRepo.NewOutboundRepository(dbManager.Core())

	// Batch 11 usecases (VAS)
	baseVAS := wmsUC.BaseVASUseCase{
		VASRepo:      vasRepo,
		OutboundRepo: outboundRepo,
		TaskRepo:     taskRepo,
		StockRepo:    stockRepo,
		MovementRepo: movementRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	createVASOrderUC := wmsUC.NewCreateVASOrderUseCase(baseVAS)
	listVASOrdersUC := wmsUC.NewListVASOrdersUseCase(baseVAS)
	startVASTaskUC := wmsUC.NewStartVASTaskUseCase(baseVAS)
	completeVASTaskUC := wmsUC.NewCompleteVASTaskUseCase(baseVAS)
	executeKittingUC := wmsUC.NewExecuteKittingUseCase(baseVAS)
	getOutboundVASStatusUC := wmsUC.NewGetOutboundVASStatusUseCase(baseVAS)
	waiveOutboundVASUC := wmsUC.NewWaiveOutboundVASUseCase(baseVAS)

	// Phase 12.1 usecases (Dynamic Slotting & Congestion)
	baseSlotting := wmsUC.BaseSlottingUseCase{
		SlottingRepo: slottingRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	updateCongestionUC := wmsUC.NewUpdateCongestionUseCase(baseSlotting)
	getCongestionUC := wmsUC.NewGetCongestionUseCase(baseSlotting)
	upsertProductSlottingUC := wmsUC.NewUpsertProductSlottingUseCase(baseSlotting)

	// Phase 12.2 usecases (Yard Management & Carrier Integration)
	yardRepo := wmsRepo.NewYardRepository(dbManager.Core())
	baseYard := wmsUC.BaseYardUseCase{
		YardRepo:   yardRepo,
		OutboxRepo: outboxRepo,
		Uow:        coreTxManager,
		Log:        log,
	}
	assignTrailerUC := wmsUC.NewAssignTrailerUseCase(baseYard)
	moveTrailerToDockUC := wmsUC.NewMoveTrailerToDockUseCase(baseYard)
	departTrailerUC := wmsUC.NewDepartTrailerUseCase(baseYard)
	listTrailersUC := wmsUC.NewListTrailersUseCase(baseYard)
	createTransportUC := wmsUC.NewCreateTransportUseCase(baseYard)
	updateTransportETAUC := wmsUC.NewUpdateTransportETAUseCase(baseYard)

	// Phase 12.3 usecases (Advanced QC & Partial Pallet)
	qcPalletRepo := wmsRepo.NewQCPalletRepository(dbManager.Core())
	baseQCPallet := wmsUC.BaseQCPalletUseCase{
		QCPalletRepo: qcPalletRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	createQCRuleUC := wmsUC.NewCreateQCRuleUseCase(baseQCPallet)
	generateQCSampleUC := wmsUC.NewGenerateQCSampleUseCase(baseQCPallet)
	recordQCSampleResultUC := wmsUC.NewRecordQCSampleResultUseCase(baseQCPallet)
	createHandlingUnitUC := wmsUC.NewCreateHandlingUnitUseCase(baseQCPallet)
	consolidatePalletsUC := wmsUC.NewConsolidatePalletsUseCase(baseQCPallet)
	splitPalletUC := wmsUC.NewSplitPalletUseCase(baseQCPallet)
	lpnService := wmsUC.NewLPNService(baseQCPallet)

	// Outbound — Repositories
	waveRepo := wmsRepo.NewWaveRepository(dbManager.Core())
	loadPlanRepo := wmsRepo.NewLoadPlanRepository(dbManager.Core())
	allocationPrefRepo := wmsUC.NewAllocationPreferenceRepository(dbManager.Core())
	pickingRepo := wmsRepo.NewPickingRepository(dbManager.Core())
	laborRepo := taskRepoPkg.NewLaborRepository(dbManager.Core())

	// Outbound — Allocation usecases
	baseAllocation := wmsUC.BaseAllocationUseCase{
		OutboundRepo:       outboundRepo,
		WaveRepo:           waveRepo,
		AllocationPrefRepo: allocationPrefRepo,
		StockRepo:          stockRepo,
		ReservationRepo:    reservationRepo,
		MovementRepo:       movementRepo,
		OrderRepo:          orderRepo,
		OutboxRepo:         outboxRepo,
		Uow:                coreTxManager,
		Log:                log,
	}
	evaluateAllocationUC := wmsUC.NewEvaluateAllocationUseCase(baseAllocation)
	allocateUC := wmsUC.NewAllocateUseCase(baseAllocation)
	releaseAllocationUC := wmsUC.NewReleaseAllocationUseCase(baseAllocation)
	getAllocationByOrderUC := wmsUC.NewGetAllocationByOrderUseCase(baseAllocation)
	listOutboundsUC := wmsUC.NewListOutboundsUseCase(baseAllocation)
	getOutboundByIDUC := wmsUC.NewGetOutboundByIDUseCase(baseAllocation)
	upsertAllocationPrefUC := wmsUC.NewUpsertAllocationPreferenceUseCase(baseAllocation)
	listAllocationPrefsUC := wmsUC.NewListAllocationPreferencesUseCase(baseAllocation)

	// Outbound — Wave & Load Plan usecases
	baseWave := wmsUC.BaseWaveUseCase{
		OutboundRepo: outboundRepo,
		WaveRepo:     waveRepo,
		PickingRepo:  pickingRepo,
		TaskRepo:     taskRepo,
		LoadPlanRepo: loadPlanRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	generateWaveUC := wmsUC.NewGenerateWaveUseCase(baseWave)
	listWavesUC := wmsUC.NewListWavesUseCase(baseWave)
	getWaveByIDUC := wmsUC.NewGetWaveByIDUseCase(baseWave)
	planWaveUC := wmsUC.NewPlanWaveUseCase(baseWave)
	cancelWaveUC := wmsUC.NewCancelWaveUseCase(baseWave)
	createLoadPlanUC := wmsUC.NewCreateLoadPlanUseCase(baseWave)
	getLoadPlanByIDUC := wmsUC.NewGetLoadPlanByIDUseCase(baseWave)
	listLoadPlansUC := wmsUC.NewListLoadPlansUseCase(baseWave)

	// Outbound — Picking usecases
	basePicking := wmsUC.BasePickingUseCase{
		OutboundRepo:    outboundRepo,
		ExceptionRepo:   wmsRepo.NewOutboundExceptionRepository(dbManager.Core()),
		PickingRepo:     pickingRepo,
		WaveRepo:        waveRepo,
		TaskRepo:        taskRepo,
		LaborRepo:       laborRepo,
		StockRepo:       stockRepo,
		ReservationRepo: reservationRepo,
		MovementRepo:    movementRepo,
		OutboxRepo:      outboxRepo,
		Uow:             coreTxManager,
		Log:             log,
	}
	generatePickingUC := wmsUC.NewGeneratePickingUseCase(basePicking)
	releaseWaveUC := wmsUC.NewReleaseWaveUseCase(baseWave, generatePickingUC)
	startPickingUC := wmsUC.NewStartPickingUseCase(basePicking)
	confirmPickLineUC := wmsUC.NewConfirmPickLineUseCase(basePicking)
	shortPickUC := wmsUC.NewShortPickUseCase(basePicking)
	shortPickAlternativesUC := wmsUC.NewGetShortPickAlternativesUseCase(basePicking)
	generateShortPickReplenishmentUC := wmsUC.NewGenerateShortPickReplenishmentUseCase(basePicking)
	cancelPickLineUC := wmsUC.NewCancelPickLineUseCase(basePicking)
	completePickingUC := wmsUC.NewCompletePickingUseCase(basePicking)
	listPickingsUC := wmsUC.NewListPickingsUseCase(basePicking)
	getPickingByIDUC := wmsUC.NewGetPickingByIDUseCase(basePicking)

	// Outbound — Replenishment usecases
	baseReplenishment := wmsUC.BaseReplenishmentUseCase{
		StockRepo:    stockRepo,
		MovementRepo: movementRepo,
		TaskRepo:     taskRepo,
		ReplenRepo:   wmsRepo.NewReplenishmentRepository(dbManager.Core()),
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	generateReplenishmentUC := wmsUC.NewGenerateReplenishmentUseCase(baseReplenishment)
	evaluateReplenishmentUC := wmsUC.NewEvaluateReplenishmentUseCase(baseReplenishment)
	generateEngineReplenishmentUC := wmsUC.NewGenerateEngineReplenishmentUseCase(baseReplenishment, evaluateReplenishmentUC, generateReplenishmentUC)
	startReplenishmentUC := wmsUC.NewStartReplenishmentUseCase(baseReplenishment)
	completeReplenishmentUC := wmsUC.NewCompleteReplenishmentUseCase(baseReplenishment)
	listReplenishmentsUC := wmsUC.NewListReplenishmentsUseCase(baseReplenishment)

	// Outbound — Packing usecases
	basePacking := wmsUC.BasePackingUseCase{
		PackingRepo:  wmsRepo.NewPackingRepository(dbManager.Core()),
		OutboundRepo: outboundRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	startPackingUC := wmsUC.NewStartPackingUseCase(basePacking)
	confirmPackingDetailUC := wmsUC.NewConfirmPackingDetailUseCase(basePacking)
	completePackingUC := wmsUC.NewCompletePackingUseCase(basePacking)
	listPackingsUC := wmsUC.NewListPackingsUseCase(basePacking)
	getPackingByIDUC := wmsUC.NewGetPackingByIDUseCase(basePacking)

	// Outbound — Shipment usecases
	baseShipment := wmsUC.BaseShipmentUseCase{
		ShipmentRepo:    wmsRepo.NewShipmentRepository(dbManager.Core()),
		OutboundRepo:    outboundRepo,
		LoadPlanRepo:    loadPlanRepo,
		VASRepo:         vasRepo,
		StockRepo:       stockRepo,
		MovementRepo:    movementRepo,
		ReservationRepo: reservationRepo,
		OutboxRepo:      outboxRepo,
		Uow:             coreTxManager,
		DB:              dbManager.Core(),
		Log:             log,
	}
	createShipmentUC := wmsUC.NewCreateShipmentUseCase(baseShipment)
	dispatchShipmentUC := wmsUC.NewDispatchShipmentUseCase(baseShipment)
	listShipmentsUC := wmsUC.NewListShipmentsUseCase(baseShipment)
	getShipmentByIDUC := wmsUC.NewGetShipmentByIDUseCase(baseShipment)
	markShipmentInTransitUC := wmsUC.NewMarkShipmentInTransitUseCase(baseShipment)
	confirmDeliveryUC := wmsUC.NewConfirmDeliveryUseCase(baseShipment)
	failDeliveryUC := wmsUC.NewFailDeliveryUseCase(baseShipment)
	returnToWarehouseUC := wmsUC.NewReturnToWarehouseUseCase(baseShipment)

	// Outbound — Enterprise workflow (Approvals, Exceptions, Labels)
	baseOutboundEnterprise := wmsUC.BaseOutboundEnterpriseUseCase{
		ApprovalRepo:  wmsRepo.NewOutboundApprovalRepository(dbManager.Core()),
		ExceptionRepo: wmsRepo.NewOutboundExceptionRepository(dbManager.Core()),
		LabelRepo:     wmsRepo.NewShippingLabelRepository(dbManager.Core()),
		OutboundRepo:  outboundRepo,
		ShipmentRepo:  wmsRepo.NewShipmentRepository(dbManager.Core()),
		OutboxRepo:    outboxRepo,
		Uow:           coreTxManager,
		Log:           log,
	}
	requestApprovalUC := wmsUC.NewRequestApprovalUseCase(baseOutboundEnterprise)
	approveOutboundUC := wmsUC.NewApproveOutboundUseCase(baseOutboundEnterprise)
	rejectOutboundUC := wmsUC.NewRejectOutboundUseCase(baseOutboundEnterprise)
	listApprovalsUC := wmsUC.NewListApprovalsUseCase(baseOutboundEnterprise)
	recordExceptionUC := wmsUC.NewRecordExceptionUseCase(baseOutboundEnterprise)
	resolveExceptionUC := wmsUC.NewResolveExceptionUseCase(baseOutboundEnterprise)
	listExceptionsUC := wmsUC.NewListExceptionsUseCase(baseOutboundEnterprise)
	generateShippingLabelUC := wmsUC.NewGenerateShippingLabelUseCase(baseOutboundEnterprise)
	getShippingLabelsUC := wmsUC.NewGetShippingLabelsUseCase(baseOutboundEnterprise)
	lookupShippingLabelUC := wmsUC.NewLookupShippingLabelUseCase(baseOutboundEnterprise)
	publicPODUC := wmsUC.NewPublicPODUseCase(baseOutboundEnterprise)

	wmsHandler := wmsHTTP.NewHandler(
		getInboundUC,
		getInboundByIDUC,
		createInboundUC,
		updateInboundUC,
		releaseInboundUC,
		arriveInboundUC,
		cancelInboundUC,
		startReceivingUC,
		scanReceivingUC,
		confirmReceivingUC,
		listReceivingTasksUC,
		startQCUC,
		passQCUC,
		failQCUC,
		rejectQCUC,
		generatePutawayUC,
		startPutawayUC,
		confirmPutawayUC,
		listPutawayTasksUC,
		createASNUC,
		listASNUC,
		createDockAptUC,
		listDockAptsUC,
		listDocksUC,
		truckCheckinUC,
		truckArrivalUC,
		evaluateCrossDockUC,
		executeCrossDockUC,
		reportBinDeniedUC,
		recalculatePutawayUC,
		getAlternativeBinsUC,
		createVASOrderUC,
		listVASOrdersUC,
		startVASTaskUC,
		completeVASTaskUC,
		executeKittingUC,
		getOutboundVASStatusUC,
		waiveOutboundVASUC,
		updateCongestionUC,
		getCongestionUC,
		upsertProductSlottingUC,
		assignTrailerUC,
		moveTrailerToDockUC,
		departTrailerUC,
		listTrailersUC,
		createTransportUC,
		updateTransportETAUC,
		createQCRuleUC,
		generateQCSampleUC,
		recordQCSampleResultUC,
		createHandlingUnitUC,
		consolidatePalletsUC,
		splitPalletUC,
		lpnService,
		evaluateAllocationUC,
		allocateUC,
		releaseAllocationUC,
		getAllocationByOrderUC,
		listOutboundsUC,
		getOutboundByIDUC,
		upsertAllocationPrefUC,
		listAllocationPrefsUC,
		generateWaveUC,
		listWavesUC,
		getWaveByIDUC,
		planWaveUC,
		releaseWaveUC,
		cancelWaveUC,
		createLoadPlanUC,
		getLoadPlanByIDUC,
		listLoadPlansUC,
		generatePickingUC,
		startPickingUC,
		confirmPickLineUC,
		shortPickUC,
		shortPickAlternativesUC,
		generateShortPickReplenishmentUC,
		cancelPickLineUC,
		completePickingUC,
		listPickingsUC,
		getPickingByIDUC,
		generateReplenishmentUC,
		evaluateReplenishmentUC,
		generateEngineReplenishmentUC,
		startReplenishmentUC,
		completeReplenishmentUC,
		listReplenishmentsUC,
		startPackingUC,
		confirmPackingDetailUC,
		completePackingUC,
		listPackingsUC,
		getPackingByIDUC,
		createShipmentUC,
		dispatchShipmentUC,
		listShipmentsUC,
		getShipmentByIDUC,
		markShipmentInTransitUC,
		confirmDeliveryUC,
		failDeliveryUC,
		returnToWarehouseUC,
		requestApprovalUC,
		approveOutboundUC,
		rejectOutboundUC,
		listApprovalsUC,
		recordExceptionUC,
		resolveExceptionUC,
		listExceptionsUC,
		generateShippingLabelUC,
		getShippingLabelsUC,
		lookupShippingLabelUC,
		publicPODUC,
	)

	// ---- Task Orchestration Module -------------------------------------

	baseTaskOrch := taskUC.BaseTaskOrchestration{
		TaskRepo:     taskRepo,
		PickingRepo:  basePicking.PickingRepo,
		OutboundRepo: basePicking.OutboundRepo,
		OutboxRepo:   outboxRepo,
		Uow:          coreTxManager,
		Log:          log,
	}
	getTaskQueueUC := taskUC.NewGetTaskQueueUseCase(baseTaskOrch)
	assignTaskUC := taskUC.NewAssignTaskUseCase(baseTaskOrch)
	startTaskUC := taskUC.NewStartTaskUseCase(baseTaskOrch)
	completeTaskUC := taskUC.NewCompleteTaskUseCase(baseTaskOrch)
	failTaskUC := taskUC.NewFailTaskUseCase(baseTaskOrch)

	// Phase 12.4 usecases
	upsertWorkerUC := taskUC.NewUpsertWorkerProfileUseCase(baseTaskOrch, laborRepo)
	laborStandardsUC := taskUC.NewLaborStandardsUseCase(baseTaskOrch, laborRepo)
	taskBatchingEngine := taskUC.NewTaskBatchingEngine(baseTaskOrch, laborRepo)
	triggerOptUC := taskUC.NewTriggerOptimizationUseCase(taskBatchingEngine)
	completeTaskLaborUC := taskUC.NewCompleteTaskWithLaborUseCase(baseTaskOrch, laborRepo)

	// EWM Optimization Hook (Batch 15.3)
	optWorker := taskWorker.NewOptimizationWorker(taskBatchingEngine, taskRepo, log)
	outboxWorker.RegisterHandler("TaskCompleted", optWorker.HandleTaskCompleted)
	outboxWorker.RegisterHandler("ShipmentDispatched", billingUC.HandleShipmentDispatched)
	outboxWorker.RegisterHandler(omsUC.EventPurchaseOrderCreated, intercompanyConsumer.Handle)
	outboxWorker.RegisterHandler(omsUC.EventPurchaseOrderCreatedLegacy, intercompanyConsumer.Handle)

	// Phase 13.1 usecases
	timeoutScannerUC := taskUC.NewTaskTimeoutScannerUseCase(baseTaskOrch, laborRepo)

	taskHandler := taskHTTP.NewHandler(
		getTaskQueueUC,
		assignTaskUC,
		startTaskUC,
		completeTaskUC,
		failTaskUC,
		upsertWorkerUC,
		laborStandardsUC,
		triggerOptUC,
		completeTaskLaborUC,
		timeoutScannerUC,
	)

	// ---- System Observability Handler ----------------------------------

	systemHandler := obsHTTP.NewHandler(outboxRepo, dbManager.Core())

	// ---- Dashboard CQRS Read Models ------------------------------------

	dashboardRepository := dashboardRepo.NewDashboardRepository(dbManager.Core())
	dashboardUseCase := dashboardUC.NewDashboardUseCase(dashboardRepository)
	dashboardHandler := dashboardHTTP.NewHandler(dashboardUseCase)

	customerPortalRepository := customerPortalRepo.NewRepository(dbManager.Core(), dbManager.Platform(), dbManager.IAM())
	customerPortalUseCase := customerPortalUC.NewCustomerPortalUseCase(customerPortalRepository)
	customerPortalHandler := customerPortalHTTP.NewHandler(customerPortalUseCase)

	supplierPortalRepository := supplierPortalRepo.NewRepository(dbManager.Core(), dbManager.Platform(), dbManager.IAM())
	supplierPortalUseCase := supplierPortalUC.NewSupplierPortalUseCase(supplierPortalRepository)
	supplierPortalHandler := supplierPortalHTTP.NewHandler(supplierPortalUseCase)

	controlTowerRepository := controlTowerRepo.NewControlTowerRepository(dbManager.Core())
	controlTowerUseCase := controlTowerUC.NewControlTowerUseCase(controlTowerRepository)
	controlTowerHandler := controlTowerHTTP.NewHandler(controlTowerUseCase)

	// ---- Health Checker ------------------------------------------------

	healthChecker := observability.NewHealthChecker(dbManager)

	// ---- Gin Router ----------------------------------------------------

	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(
		middleware.RequestID(),
		middleware.Recovery(log),
		middleware.RequestLogger(log),
		middleware.SecurityHeaders(),
		middleware.CORS(cfg.CORS.AllowedOrigins, cfg.CORS.AllowCredentials),
		middleware.BodySizeLimiter(cfg.Server.MaxBodySize),
		middleware.RateLimiter(cfg.RateLimit.RPS, cfg.RateLimit.Burst, log),
	)

	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Register observability routes (no auth).
	observability.RegisterRoutes(engine, healthChecker)

	// Register API routes under /api/v1.
	v1 := engine.Group("/api/v1")
	v1.Use(middleware.Idempotency(redisClient, 24*time.Hour))

	// Register log viewer (protected by token or environment check).
	logDir := cfg.Logging.FilePath
	if logDir == "" {
		logDir = "./logs"
	}
	logViewerHandler := logviewer.NewHandler(logDir, cfg.LogViewer.Token, cfg.App.Env)
	logviewer.RegisterRoutes(v1, logViewerHandler)

	iamHTTP.RegisterRoutes(v1, iamHandler, authMw)
	iamHTTP.RegisterAdminRoutes(v1, adminHandler, authMw)
	masterHTTP.RegisterRoutes(v1, masterHandler, authMw)
	invHTTP.RegisterRoutes(v1, invHandler, authMw)
	omsHTTP.RegisterRoutes(v1, omsHandler, authMw)
	tmsHTTP.RegisterRoutes(v1, tmsHandler, authMw)
	formsHTTP.RegisterRoutes(v1, formHandler, authMw)
	wmsHTTP.RegisterRoutes(v1, wmsHandler, authMw)
	taskHTTP.RegisterRoutes(v1, taskHandler, authMw)
	obsHTTP.RegisterRoutes(v1, systemHandler, authMw)
	dashboardHTTP.RegisterRoutes(v1, dashboardHandler, authMw)
	customerPortalHTTP.RegisterRoutes(v1, customerPortalHandler, authMw)
	supplierPortalHTTP.RegisterRoutes(v1, supplierPortalHandler, authMw)
	controlTowerHTTP.RegisterRoutes(v1, controlTowerHandler, authMw)
	alertHTTP.RegisterRoutes(v1, alertHandler, authMw)
	documentHTTP.RegisterRoutes(v1, documentHTTP.NewHandler(documentService), authMw)
	erpHTTP.RegisterRoutes(v1, erpHandler, authMw)

	// ---- Reporting Module ----------------------------------------------
	reportingRepo := reportingRepo.NewReportingRepository(dbManager.Core())
	reportingUseCase := reportingUC.NewReportingUseCase(reportingRepo)
	reportingExportService := reportingUC.NewExportService(reportingRepo, reportingUseCase, outboxRepo, outboxRepo, "./storage/report-exports", log)
	reportingHandler := reportingHTTP.NewHandler(reportingUseCase, reportingExportService)
	reportingHTTP.RegisterRoutes(v1, reportingHandler, authMw)

	// ---- Analytics Module ----------------------------------------------
	analyticsRepo := analyticsRepo.NewAnalyticsRepository(dbManager.Core())
	analyticsUC := analyticsUC.NewAnalyticsUseCase(analyticsRepo)
	analyticsHandler := analyticsHTTP.NewHandler(analyticsUC)
	analyticsHTTP.RegisterRoutes(v1, analyticsHandler, authMw)

	// ---- HTTP Server ---------------------------------------------------

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	return &App{
		cfg:        cfg,
		log:        log,
		httpServer: srv,
		dbManager:  dbManager,
		redisCache: redisCache,
		workers:    []Worker{projWorker, expiryWorker, outboxWorker, analyticsBatchWorker, alertScheduler, documentService, reportingExportService, erpSchedulerWorker, erpRetryWorker},
	}, nil
}

// Run starts the HTTP server and background workers.
// It blocks until an OS signal is received, then gracefully shuts down.
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start background workers.
	for _, w := range a.workers {
		worker := w
		go worker.Run(ctx)
	}

	// Start HTTP server in the background.
	go func() {
		a.log.Info("HTTP server starting", zap.String("addr", a.httpServer.Addr))
		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.log.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// Wait for OS shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.log.Info("shutdown signal received — gracefully stopping")
	cancel() // Signal all workers to stop.

	// Graceful HTTP server shutdown with timeout.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		a.log.Error("HTTP server forced shutdown", zap.Error(err))
	}

	a.dbManager.Close()
	a.log.Info("application stopped cleanly")
	return nil
}
