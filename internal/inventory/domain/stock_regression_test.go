package domain

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/rifqyar/wms-backend/internal/shared"
)

func TestInventoryBalanceReserveRejectsOversell(t *testing.T) {
	balance := InventoryBalance{
		InventoryStatus: InventoryStatusAvailable,
		QtyOnHand:       10,
		QtyAvailable:    10,
		QtyAllocated:    0,
	}

	if err := balance.Reserve(7); err != nil {
		t.Fatalf("Reserve(7) error = %v", err)
	}
	if balance.QtyAvailable != 3 || balance.QtyAllocated != 7 {
		t.Fatalf("balance after reserve = available %v allocated %v, want 3/7", balance.QtyAvailable, balance.QtyAllocated)
	}

	if err := balance.Reserve(4); err != shared.ErrInsufficientStock {
		t.Fatalf("Reserve(4) error = %v, want insufficient stock", err)
	}
	if balance.QtyAvailable != 3 || balance.QtyAllocated != 7 {
		t.Fatalf("oversell attempt mutated balance = available %v allocated %v, want 3/7", balance.QtyAvailable, balance.QtyAllocated)
	}
}

func TestInventoryBalanceConcurrentReserveSameSKUCannotOversell(t *testing.T) {
	balance := InventoryBalance{
		InventoryStatus: InventoryStatusAvailable,
		QtyOnHand:       10,
		QtyAvailable:    10,
		QtyAllocated:    0,
	}

	var (
		mu        sync.Mutex
		wg        sync.WaitGroup
		successes int32
	)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			if err := balance.Reserve(3); err == nil {
				atomic.AddInt32(&successes, 1)
			}
		}()
	}
	wg.Wait()

	if successes != 3 {
		t.Fatalf("successful reservations = %d, want 3", successes)
	}
	if balance.QtyAllocated != 9 || balance.QtyAvailable != 1 {
		t.Fatalf("balance = allocated %v available %v, want 9/1", balance.QtyAllocated, balance.QtyAvailable)
	}
}

func TestInventoryBalanceReleaseRejectsOverRelease(t *testing.T) {
	balance := InventoryBalance{
		InventoryStatus: InventoryStatusAvailable,
		QtyOnHand:       10,
		QtyAvailable:    3,
		QtyAllocated:    7,
	}

	if err := balance.ReleaseAllocation(8); err != shared.ErrInvalidQuantity {
		t.Fatalf("ReleaseAllocation(8) error = %v, want invalid quantity", err)
	}
	if balance.QtyAvailable != 3 || balance.QtyAllocated != 7 {
		t.Fatalf("over-release mutated balance = available %v allocated %v, want 3/7", balance.QtyAvailable, balance.QtyAllocated)
	}
}
