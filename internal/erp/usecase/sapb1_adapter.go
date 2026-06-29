package usecase

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rifqyar/wms-backend/internal/erp/domain"
)

type ConnectionTestResult struct {
	Status      string `json:"status"`
	Message     string `json:"message"`
	ERPType     string `json:"erp_type"`
	Company     string `json:"company_database"`
	Permissions string `json:"permissions"`
}

type ERPAdapter interface {
	TestConnection(ctx context.Context, connection *domain.ERPConnection) ConnectionTestResult
}

type SAPB1Adapter struct{}

func NewSAPB1Adapter() *SAPB1Adapter { return &SAPB1Adapter{} }

func (a *SAPB1Adapter) TestConnection(ctx context.Context, connection *domain.ERPConnection) ConnectionTestResult {
	result := ConnectionTestResult{
		Status:  domain.ConnectionConfigurationInvalid,
		ERPType: domain.ERPTypeSAPBusinessOne,
		Company: connection.CompanyDatabase,
	}
	if strings.TrimSpace(connection.BaseURL) == "" || strings.TrimSpace(connection.CompanyDatabase) == "" ||
		strings.TrimSpace(connection.Username) == "" || strings.TrimSpace(connection.PasswordSecret) == "" {
		result.Message = "Base URL, company database, username, and password are required."
		return result
	}
	if _, err := url.ParseRequestURI(connection.BaseURL); err != nil {
		result.Message = "Base URL is invalid."
		return result
	}

	timeout := time.Duration(connection.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	httpClient := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
	payload, _ := json.Marshal(map[string]string{
		"CompanyDB": connection.CompanyDatabase,
		"UserName":  connection.Username,
		"Password":  connection.PasswordSecret,
	})
	endpoint := strings.TrimRight(connection.BaseURL, "/") + "/b1s/v1/Login"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		result.Message = err.Error()
		return result
	}
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := httpClient.Do(req)
	if err != nil {
		result.Status = classifyNetworkError(err)
		result.Message = err.Error()
		return result
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	result.Message = strings.TrimSpace(string(body))
	if result.Message == "" {
		result.Message = resp.Status
	}
	result.Permissions = "Service Layer login verified"
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		result.Status = domain.ConnectionConnected
		result.Message = "Connected"
		result.Permissions = "Login, session creation, and company access verified"
		return result
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		result.Status = domain.ConnectionAuthFailed
		if resp.StatusCode == http.StatusForbidden {
			result.Status = domain.ConnectionPermissionDenied
		}
		return result
	}
	if resp.StatusCode == http.StatusNotFound {
		result.Status = domain.ConnectionCompanyNotFound
		return result
	}
	if time.Since(start) >= timeout {
		result.Status = domain.ConnectionTimeout
		return result
	}
	result.Status = domain.ConnectionDisconnected
	return result
}

func classifyNetworkError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return domain.ConnectionTimeout
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return domain.ConnectionTimeout
	}
	return domain.ConnectionDisconnected
}
