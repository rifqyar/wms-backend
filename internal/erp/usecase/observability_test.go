package usecase

import "testing"

func TestERPHealthGaugeValue(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   float64
	}{
		{name: "connected", status: "CONNECTED", want: 1},
		{name: "healthy case insensitive", status: "healthy", want: 1},
		{name: "degraded", status: "DEGRADED", want: 0},
		{name: "disabled", status: "DISABLED", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := erpHealthGaugeValue(tt.status); got != tt.want {
				t.Fatalf("erpHealthGaugeValue(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}
