package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestRequireIdempotencyKeyRejectsMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/critical", RequestID(), RequireIdempotencyKey(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/critical", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestRequireIdempotencyKeyAllowsPresentHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/critical", RequireIdempotencyKey(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/critical", nil)
	req.Header.Set(HeaderIdempotencyKey, "order-123-cancel")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestRequireIdempotencyKeyRejectsBlankHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/critical", RequireIdempotencyKey(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/critical", nil)
	req.Header.Set(HeaderIdempotencyKey, "   ")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestIdempotencyReturnsCachedResponseForDuplicateRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	defer redisClient.Close()

	router := gin.New()
	calls := 0
	router.POST("/critical", Idempotency(redisClient, time.Hour), func(c *gin.Context) {
		calls++
		c.JSON(http.StatusCreated, gin.H{"call": calls})
	})

	firstReq := httptest.NewRequest(http.MethodPost, "/critical", nil)
	firstReq.Header.Set(HeaderIdempotencyKey, "same-operation")
	firstRec := httptest.NewRecorder()
	router.ServeHTTP(firstRec, firstReq)

	secondReq := httptest.NewRequest(http.MethodPost, "/critical", nil)
	secondReq.Header.Set(HeaderIdempotencyKey, "same-operation")
	secondRec := httptest.NewRecorder()
	router.ServeHTTP(secondRec, secondReq)

	if calls != 1 {
		t.Fatalf("expected handler to run once, ran %d times", calls)
	}
	if firstRec.Code != secondRec.Code {
		t.Fatalf("expected cached status %d, got %d", firstRec.Code, secondRec.Code)
	}
	if firstRec.Body.String() != secondRec.Body.String() {
		t.Fatalf("expected cached body %q, got %q", firstRec.Body.String(), secondRec.Body.String())
	}
	if secondRec.Header().Get("X-Idempotency-Hit") != "true" {
		t.Fatal("expected duplicate response to include X-Idempotency-Hit")
	}
}

func TestIdempotencyScopesCacheByMethodAndPath(t *testing.T) {
	gin.SetMode(gin.TestMode)

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	defer redisClient.Close()

	router := gin.New()
	router.Use(Idempotency(redisClient, time.Hour))
	router.POST("/orders/1/cancel", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"operation": "cancel"})
	})
	router.POST("/orders/1/hold", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"operation": "hold"})
	})

	cancelReq := httptest.NewRequest(http.MethodPost, "/orders/1/cancel", nil)
	cancelReq.Header.Set(HeaderIdempotencyKey, "same-key")
	cancelRec := httptest.NewRecorder()
	router.ServeHTTP(cancelRec, cancelReq)

	holdReq := httptest.NewRequest(http.MethodPost, "/orders/1/hold", nil)
	holdReq.Header.Set(HeaderIdempotencyKey, "same-key")
	holdRec := httptest.NewRecorder()
	router.ServeHTTP(holdRec, holdReq)

	if holdRec.Header().Get("X-Idempotency-Hit") == "true" {
		t.Fatal("same idempotency key on a different path should not hit cache")
	}
	if cancelRec.Body.String() == holdRec.Body.String() {
		t.Fatal("different paths should keep independent idempotency responses")
	}
}
