//go:build ignore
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

	"github.com/rifqyar/wms-backend/configs"
	"github.com/rifqyar/wms-backend/internal/infrastructure/cache"
	"github.com/rifqyar/wms-backend/internal/infrastructure/database"
	outbox "github.com/rifqyar/wms-backend/internal/infrastructure/messaging/outbox"
	"github.com/rifqyar/wms-backend/internal/infrastructure/security"
	"github.com/rifqyar/wms-backend/internal/infrastructure/transaction"

	iamHTTP "github.com/rifqyar/wms-backend/internal/iam/delivery/http"
	iamDomain "github.com/rifqyar/wms-backend/internal/iam/domain"
	iamRepo "github.com/rifqyar/wms-backend/internal/iam/repository"
	iamUC "github.com/rifqyar/wms-backend/internal/iam/usecase"

	invHTTP "github.com/rifqyar/wms-backend/internal/inventory/delivery/http"
	invProjection "github.com/rifqyar/wms-backend/internal/inventory/projection"
	invRepo "github.com/rifqyar/wms-backend/internal/inventory/repository"
	invSvc "github.com/rifqyar/wms-backend/internal/inventory/service"
	invUC "github.com/rifqyar/wms-backend/internal/inventory/usecase"
	invWorker "github.com/rifqyar/wms-backend/internal/inventory/worker"

	omsHTTP "github.com/rifqyar/wms-backend/internal/oms/delivery/http"
	omsRepo "github.com/rifqyar/wms-backend/internal/oms/repository"
	omsUC "github.com/rifqyar/wms-backend/internal/oms/usecase"

	wmsHTTP "github.com/rifqyar/wms-backend/internal/wms/delivery/http"
	wmsRepo "github.com/rifqyar/wms-backend/internal/wms/repository"
	wmsUC "github.com/rifqyar/wms-backend/internal/wms/usecase"

	"github.com/rifqyar/wms-backend/internal/observability"
	"github.com/rifqyar/wms-backend/internal/shared/event"
	"github.com/rifqyar/wms-backend/pkg/csrf"
	"github.com/rifqyar/wms-backend/pkg/jwtutil"
	"github.com/rifqyar/wms-backend/pkg/middleware"

	_ "github.com/rifqyar/wms-backend/internal/iam/domain" // for type reference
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

	redisClient, err := cache.NewRedisClient(cfg.Redis, log)
	if err != nil {
		return nil, fmt.Errorf("redis: %w", err)
	}
	redisCache := cache.NewRedisCache(redisClient, log)

	// Transaction managers per database.
	coreTxManager := transaction.NewGORMTransactionManager(dbManager.Core())
	iamTxManager := transaction.NewGORMTransactionManager(dbManager.IAM())
	_ = iamTxManager // available for IAM usecases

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
	_ = iamRepo.NewRoleRepository(dbManager.IAM())

	loginUC := iamUC.NewLoginUseCase(userRepo, sessionRepo, jwtManager, log, cfg.JWT.RefreshExpiry)
	refreshUC := iamUC.NewRefreshTokenUseCase(sessionRepo, userRepo, jwtManager, log, cfg.JWT.RefreshExpiry)
	logoutUC := iamUC.NewLogoutUseCase(sessionRepo, log)
	iamHandler := iamHTTP.NewHandler(loginUC, refreshUC, logoutUC)

	// ---- Inventory Module ----------------------------------------------

	stockRepo := invRepo.NewGORMStockRepository(dbManager.Core())
	movementRepo := invRepo.NewGORMMovementRepository(dbManager.Core())
	reservationRepo := invRepo.NewGORMReservationRepository(dbManager.Core())

	allocSvc := invSvc.NewAllocationService(stockRepo, reservationRepo, movementRepo, coreTxManager, log)
	validationSvc := invSvc.NewValidationService(stockRepo)

	getBalanceUC := invUC.NewGetBalanceUseCase(stockRepo)
	reserveStockUC := invUC.NewReserveStockUseCase(allocSvc, validationSvc)
	invHandler := invHTTP.NewHandler(getBalanceUC, reserveStockUC)

	// Inventory workers.
	projUpdater := invProjection.NewBalanceProjectionUpdater(dbManager.Core(), log)
	projWorker := invWorker.NewProjectionWorker(stockRepo, projUpdater, log, 30*time.Second)
	expiryWorker := invWorker.NewReservationExpiryWorker(reservationRepo, stockRepo, log, 1*time.Minute)

	// ---- OMS Module ----------------------------------------------------

	orderRepo := omsRepo.NewGORMOrderRepository(dbManager.Core())
	getOrdersUC := omsUC.NewGetOrdersUseCase(orderRepo)
	createOrderUC := omsUC.NewCreateOrderUseCase(orderRepo)
	omsHandler := omsHTTP.NewHandler(getOrdersUC, createOrderUC)

	// ---- WMS Module ----------------------------------------------------

	inboundRepo := wmsRepo.NewGORMInboundRepository(dbManager.Core())
	getInboundUC := wmsUC.NewGetInboundUseCase(inboundRepo)
	createInboundUC := wmsUC.NewCreateInboundUseCase(inboundRepo)
	wmsHandler := wmsHTTP.NewHandler(getInboundUC, createInboundUC)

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

	// Register observability routes (no auth).
	observability.RegisterRoutes(engine, healthChecker)

	// Register API routes under /api/v1.
	v1 := engine.Group("/api/v1")
	iamHTTP.RegisterRoutes(v1, iamHandler, authMw)
	invHTTP.RegisterRoutes(v1, invHandler, authMw)
	omsHTTP.RegisterRoutes(v1, omsHandler, authMw)
	wmsHTTP.RegisterRoutes(v1, wmsHandler, authMw)

	// ---- HTTP Server ---------------------------------------------------

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      engine,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Suppress unused variable warnings for illustration.
	_ = security.HashPassword
	_ = iamDomain.UserStatusActive
	_ = redisCache
	_ = outboxWorker

	return &App{
		cfg:        cfg,
		log:        log,
		httpServer: srv,
		dbManager:  dbManager,
		redisCache: redisCache,
		workers:    []Worker{projWorker, expiryWorker},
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

	a.log.Info("shutdown signal received â€” gracefully stopping")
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

