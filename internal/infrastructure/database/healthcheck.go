package database

import (
	"context"
)

// HealthStatus merepresentasikan status kesehatan dari sebuah database
type HealthStatus struct {
	Database string `json:"database"`
	Status   string `json:"status"` // "UP" atau "DOWN"
	Error    string `json:"error,omitempty"`
}

// CheckHealth mengecek koneksi ke semua database yang sedang aktif
func (m *Manager) CheckHealth(ctx context.Context) []HealthStatus {
	var statuses []HealthStatus
	pings := m.Ping(ctx)

	for key, err := range pings {
		status := HealthStatus{
			Database: string(key),
			Status:   "UP",
		}
		if err != nil {
			status.Status = "DOWN"
			status.Error = err.Error()
		}
		statuses = append(statuses, status)
	}

	return statuses
}
