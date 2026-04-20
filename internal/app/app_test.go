package app

import (
	"context"
	"testing"

	"re-partners-test/internal/model"
)

var defaultSizes = []int64{250, 500, 1000, 2000, 5000}

func newTestApp() *App {
	return &App{
		productPack: &model.ProductPack{
			Name:  "test",
			Sizes: defaultSizes,
		},
	}
}

func TestCreateOrder(t *testing.T) {
	tests := []struct {
		name        string
		order       int64
		expected    []*model.OrderPack
		expectError bool
	}{
		{
			name:        "zero order returns error",
			order:       0,
			expectError: true,
		},
		{
			name:        "negative order returns error",
			order:       -1,
			expectError: true,
		},
		{
			name:        "order exceeding max returns error",
			order:       maxOrderSize + 1,
			expectError: true,
		},
		{
			name:     "one unit rounds up to smallest pack",
			order:    1,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}},
		},

		{
			name:     "exact 250",
			order:    250,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}},
		},
		{
			name:     "exact 500",
			order:    500,
			expected: []*model.OrderPack{{Size: 500, Quantity: 1}},
		},
		{
			name:     "exact 1000",
			order:    1000,
			expected: []*model.OrderPack{{Size: 1000, Quantity: 1}},
		},
		{
			name:     "exact 2000",
			order:    2000,
			expected: []*model.OrderPack{{Size: 2000, Quantity: 1}},
		},
		{
			name:     "exact 5000",
			order:    5000,
			expected: []*model.OrderPack{{Size: 5000, Quantity: 1}},
		},
		{
			name:     "251 uses one 500 pack",
			order:    251,
			expected: []*model.OrderPack{{Size: 500, Quantity: 1}},
		},
		{
			name:     "501 splits into 250+500",
			order:    501,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 500, Quantity: 1}},
		},
		{
			name:     "1001 splits into 250+1000",
			order:    1001,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 1000, Quantity: 1}},
		},
		{
			name:     "2001 splits into 250+2000",
			order:    2001,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 2000, Quantity: 1}},
		},
		{
			name:     "5001 splits into 250+5000",
			order:    5001,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 5000, Quantity: 1}},
		},
		{
			name:     "750 splits into 250+500",
			order:    750,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 500, Quantity: 1}},
		},
		{
			name:     "1500 splits into 500+1000",
			order:    1500,
			expected: []*model.OrderPack{{Size: 500, Quantity: 1}, {Size: 1000, Quantity: 1}},
		},

		{
			name:     "10000 uses two 5000 packs",
			order:    10000,
			expected: []*model.OrderPack{{Size: 5000, Quantity: 2}},
		},
		{
			name:     "10001 uses 250+two 5000 packs",
			order:    10001,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 5000, Quantity: 2}},
		},
		{
			name:     "12001 uses 250+2000+two 5000 packs",
			order:    12001,
			expected: []*model.OrderPack{{Size: 250, Quantity: 1}, {Size: 2000, Quantity: 1}, {Size: 5000, Quantity: 2}},
		},
		{
			name:  "4750 prefers zero overshoot over fewer packs",
			order: 4750,
			expected: []*model.OrderPack{
				{Size: 250, Quantity: 1},
				{Size: 500, Quantity: 1},
				{Size: 2000, Quantity: 2},
			},
		},
	}

	app := newTestApp()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := app.CreateOrder(context.Background(), tt.order)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got.Packs) != len(tt.expected) {
				t.Errorf("pack count mismatch: got %d packs %v, want %d packs %v",
					len(got.Packs), got.Packs, len(tt.expected), tt.expected)
				return
			}

			for i, p := range got.Packs {
				if p.Size != tt.expected[i].Size || p.Quantity != tt.expected[i].Quantity {
					t.Errorf("pack[%d]: got {Size:%d Qty:%d}, want {Size:%d Qty:%d}",
						i, p.Size, p.Quantity, tt.expected[i].Size, tt.expected[i].Quantity)
				}
			}
		})
	}
}
