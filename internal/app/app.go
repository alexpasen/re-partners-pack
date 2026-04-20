package app

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"sync"

	"re-partners-test/internal/model"
)

const maxOrderSize = 4_000_000
const maxPackSize = maxOrderSize
const maxPackTypesCount = 50

type App struct {
	mu          sync.RWMutex
	productPack *model.ProductPack
}

// NewApp builds app
func NewApp() *App {
	return &App{
		productPack: &model.ProductPack{
			Name: "default",
			Sizes: []int64{
				250,
				500,
				1000,
				2000,
				5000,
			},
		},
	}
}

// Pack returns available package sizes
func (a *App) Pack(ctx context.Context) (*model.ProductPack, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return a.productPack, nil
}

// ChangePack updates package size to required
func (a *App) ChangePack(ctx context.Context, sizes []int64) (*model.ProductPack, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if len(sizes) > maxPackTypesCount {
		return nil, &model.ConstraintsError{Msg: "too many pack types"}
	}

	dd := make(map[int64]struct{}, len(sizes))
	for _, p := range sizes {
		if _, ok := dd[p]; ok {
			return nil, &model.ConstraintsError{Msg: fmt.Sprintf("duplicated pack type: %d", p)}
		}

		dd[p] = struct{}{}
		if p <= 0 {
			return nil, &model.ConstraintsError{Msg: fmt.Sprintf("negative pack size %d", p)}
		}
		if p > maxPackSize {
			return nil, &model.ConstraintsError{Msg: fmt.Sprintf("too big pack size: %d", p)}
		}
	}

	a.productPack.Sizes = sizes
	slices.Sort(a.productPack.Sizes)

	return a.productPack, nil
}

// CreateOrder calculates and creates order
// Accepted order count is between 0 and maxOrderSize size.
func (a *App) CreateOrder(ctx context.Context, requestedCount int64) (*model.Order, error) {

	if requestedCount <= 0 || requestedCount > maxOrderSize {
		return nil, &model.ConstraintsError{Msg: fmt.Sprintf("requested count must be between 0 and %d", maxOrderSize)}
	}

	a.mu.RLock()
	sizes := make([]int64, len(a.productPack.Sizes))
	copy(sizes, a.productPack.Sizes)
	a.mu.RUnlock()

	order := model.Order{
		RequestedCount: &requestedCount,
	}
	for sz, q := range calculateOrder(sizes, requestedCount) {
		order.Packs = append(order.Packs, &model.OrderPack{
			Size:     sz,
			Quantity: q,
		})
	}

	slices.SortFunc(order.Packs, func(a, b *model.OrderPack) int {
		return cmp.Compare(a.Size, b.Size)
	})

	return &order, nil
}

func calculateOrder(sizes []int64, items int64) map[int64]int64 {
	if items <= 0 {
		return nil
	}

	maxSize := sizes[len(sizes)-1]
	upper := items + maxSize

	dp := make([]int64, upper+1)
	prev := make([]int64, upper+1)
	for i := range dp {
		dp[i] = math.MaxInt64
	}
	dp[0] = 0

	for i := int64(1); i <= upper; i++ {
		for _, sz := range sizes {
			if i < sz {
				continue
			}
			if dp[i-sz] == math.MaxInt64 {
				continue
			}
			candidate := dp[i-sz] + 1
			if candidate < dp[i] {
				dp[i] = candidate
				prev[i] = sz
			}
		}
	}

	result := int64(-1)
	for i := items; i <= upper; i++ {
		if dp[i] != math.MaxInt64 {
			result = i
			break
		}
	}

	if result == -1 {
		return nil
	}

	packs := make(map[int64]int64)
	for result > 0 {
		packs[prev[result]]++
		result -= prev[result]
	}

	return packs
}
