package usecase

import (
	"context"
	"errors"
	"sort"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rifqyar/wms-backend/internal/wms/repository"
	shared_domain "github.com/rifqyar/wms-backend/internal/shared/domain"
)

var (
	ErrNoAvailableBins     = errors.New("no available bins found matching the putaway rules")
	ErrHazmatViolation     = errors.New("no bins available that satisfy hazmat segregation rules")
	ErrTemperatureViolation = errors.New("no bins available within required temperature range")
)

// PutawayRuleEngine determines the optimal target bin for putaway operations.
type PutawayRuleEngine interface {
	SuggestBin(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, excludedBinIDs []uuid.UUID) (*shared_domain.BinLocation, error)
	SuggestAlternatives(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, limit int, excludedBinIDs []uuid.UUID) ([]*shared_domain.BinLocation, error)
}

// scoredBin holds a candidate bin along with its composite score for ranking.
type scoredBin struct {
	Bin   shared_domain.BinLocation
	Score float64
}

// DefaultPutawayRuleEngine implements the enterprise putaway rules:
// - Hazmat Segregation Policy
// - Temperature Range Compliance
// - ABC Classification Matching
// - Movement Velocity Scoring
// - Real-Time Aisle Congestion Penalty
// - Concurrency Protection (SELECT FOR UPDATE SKIP LOCKED)
type DefaultPutawayRuleEngine struct {
	db          *gorm.DB
	slottingRepo repository.SlottingRepository
}

func NewPutawayRuleEngine(db *gorm.DB, slottingRepo repository.SlottingRepository) PutawayRuleEngine {
	return &DefaultPutawayRuleEngine{db: db, slottingRepo: slottingRepo}
}

// SuggestBin returns the single highest-scored bin after applying all compliance
// filters and the dynamic scoring algorithm.
func (e *DefaultPutawayRuleEngine) SuggestBin(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, excludedBinIDs []uuid.UUID) (*shared_domain.BinLocation, error) {
	scored, err := e.scoreAndRank(ctx, tenantID, warehouseID, productID, qty, excludedBinIDs, true)
	if err != nil {
		return nil, err
	}
	if len(scored) == 0 {
		return nil, ErrNoAvailableBins
	}
	return &scored[0].Bin, nil
}

// SuggestAlternatives returns the top N scored bins.
func (e *DefaultPutawayRuleEngine) SuggestAlternatives(ctx context.Context, tenantID, warehouseID, productID uuid.UUID, qty float64, limit int, excludedBinIDs []uuid.UUID) ([]*shared_domain.BinLocation, error) {
	scored, err := e.scoreAndRank(ctx, tenantID, warehouseID, productID, qty, excludedBinIDs, false)
	if err != nil {
		return nil, err
	}

	result := make([]*shared_domain.BinLocation, 0, limit)
	for i := 0; i < len(scored) && i < limit; i++ {
		bin := scored[i].Bin // copy
		result = append(result, &bin)
	}
	return result, nil
}

// scoreAndRank is the core scoring pipeline:
// 1. Fetch candidate bins from DB (with concurrency lock if needed).
// 2. Load product slotting attributes (hazmat, temperature).
// 3. Apply hard compliance filters (reject non-compliant bins).
// 4. Score remaining bins using a composite function.
// 5. Sort by score descending.
func (e *DefaultPutawayRuleEngine) scoreAndRank(
	ctx context.Context,
	tenantID, warehouseID, productID uuid.UUID,
	qty float64,
	excludedBinIDs []uuid.UUID,
	useLock bool,
) ([]scoredBin, error) {

	// ---------- Step 1: Fetch candidate bins ----------
	var candidates []shared_domain.BinLocation

	q := e.db.WithContext(ctx)
	if useLock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})
	}
	q = q.Where("tenant_id = ? AND warehouse_id = ? AND is_active = true", tenantID, warehouseID).
		Where("bin_type = ?", 2) // Storage Bin

	if len(excludedBinIDs) > 0 {
		q = q.Where("id NOT IN ?", excludedBinIDs)
	}

	// Fetch a generous pool of candidates for in-memory scoring.
	if err := q.Order("putaway_priority DESC, aisle ASC").Limit(50).Find(&candidates).Error; err != nil {
		return nil, err
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// ---------- Step 2: Load product slotting attributes ----------
	productAttr, _ := e.slottingRepo.FindProductSlottingAttribute(ctx, tenantID, productID)
	// productAttr may be nil if no attributes are configured; that's fine.

	// ---------- Step 3: Load congestion data ----------
	congestionMap := make(map[string]float64)
	congestionList, _ := e.slottingRepo.ListCongestion(ctx, tenantID, warehouseID)
	for _, c := range congestionList {
		congestionMap[c.Aisle] = c.CongestionScore
	}

	// ---------- Step 4: Apply compliance filters & score ----------
	scored := make([]scoredBin, 0, len(candidates))

	for _, bin := range candidates {
		// --- Hazmat Segregation Policy ---
		if productAttr != nil && productAttr.IsHazmat {
			// Only allow bins in aisles starting with "HZ" (hazmat zones).
			// In a production system this would check bin zone attributes.
			if len(bin.Aisle) < 2 || bin.Aisle[:2] != "HZ" {
				continue // Skip non-hazmat zone bins
			}
		}

		// --- Temperature Compliance Policy ---
		// If the product requires a specific temperature range,
		// only allow bins in aisles starting with "CL" (cold) or "FR" (frozen).
		// In production, bin_locations would have temperature_min/max columns.
		if productAttr != nil && productAttr.MinTemperature != nil {
			if len(bin.Aisle) < 2 || (bin.Aisle[:2] != "CL" && bin.Aisle[:2] != "FR") {
				continue // Skip ambient bins for temperature-sensitive products
			}
		}

		// --- Composite Scoring ---
		score := e.computeScore(ctx, tenantID, warehouseID, bin, congestionMap)
		scored = append(scored, scoredBin{Bin: bin, Score: score})
	}

	// ---------- Step 5: Sort by score descending ----------
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return scored, nil
}

// computeScore calculates a composite bin score.
// Formula: Score = (PutawayPriority * 10) + (VelocityBonus) - (CongestionPenalty * 5)
//
// Weights:
//   PutawayPriority:  Base attractiveness of the bin (warehouse-configured).
//   VelocityBonus:    High-velocity bins (A-class) get a bonus for fast-moving SKUs.
//   CongestionPenalty: Active congestion in the aisle reduces the bin's score.
func (e *DefaultPutawayRuleEngine) computeScore(
	ctx context.Context,
	tenantID, warehouseID uuid.UUID,
	bin shared_domain.BinLocation,
	congestionMap map[string]float64,
) float64 {
	var score float64

	// Factor 1: Putaway Priority (base score)
	if bin.PutawayPriority != nil {
		score += float64(*bin.PutawayPriority) * 10.0
	}

	// Factor 2: Bin Statistics (velocity & ABC)
	stats, err := e.slottingRepo.FindBinStatistics(ctx, tenantID, warehouseID, bin.ID)
	if err == nil && stats != nil {
		// ABC Classification bonus
		switch stats.ABCClassification {
		case "A":
			score += 30.0 // High-velocity bins get large bonus
		case "B":
			score += 15.0
		case "C":
			score += 5.0
		}
		// Movement velocity bonus (normalized 0-20)
		if stats.MovementVelocity > 0 {
			velocityBonus := stats.MovementVelocity
			if velocityBonus > 20 {
				velocityBonus = 20
			}
			score += velocityBonus
		}
	}

	// Factor 3: Congestion Penalty
	if congScore, ok := congestionMap[bin.Aisle]; ok {
		score -= congScore * 5.0
	}

	return score
}

