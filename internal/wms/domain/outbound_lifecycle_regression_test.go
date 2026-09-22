package domain

import "testing"

func TestOutboundPickPackShipLifecycle(t *testing.T) {
	allowed := [][2]OutboundStatus{
		{OutboundStatusDraft, OutboundStatusConfirmed},
		{OutboundStatusConfirmed, OutboundStatusPicking},
		{OutboundStatusPicking, OutboundStatusPicked},
		{OutboundStatusPicked, OutboundStatusPacked},
		{OutboundStatusPacked, OutboundStatusShipped},
	}

	for _, transition := range allowed {
		if !transition[0].CanTransitionTo(transition[1]) {
			t.Fatalf("expected outbound transition %v -> %v to be allowed", transition[0], transition[1])
		}
	}
}

func TestOutboundLifecycleRejectsInvalidSkipsAndTerminalTransitions(t *testing.T) {
	rejected := [][2]OutboundStatus{
		{OutboundStatusDraft, OutboundStatusShipped},
		{OutboundStatusConfirmed, OutboundStatusPacked},
		{OutboundStatusPicking, OutboundStatusShipped},
		{OutboundStatusPacked, OutboundStatusPicking},
		{OutboundStatusShipped, OutboundStatusCancelled},
	}

	for _, transition := range rejected {
		if transition[0].CanTransitionTo(transition[1]) {
			t.Fatalf("expected outbound transition %v -> %v to be rejected", transition[0], transition[1])
		}
	}
}
