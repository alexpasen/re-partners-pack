package model

import "fmt"

type ProductPack struct {
	// Name of the pack sizes set
	Name string `json:"name"`

	// Sizes a set of sizes
	Sizes []int64 `json:"sizes"`
}

// OrderPack represents package of required size with quantity info.
type OrderPack struct {
	// Size package size.
	Size int64 `json:"size"`

	// Quantity amount of packages of required Size.
	Quantity int64 `json:"quantity"`
}

// Order holds order information.
type Order struct {
	// RequestedCount amount of items requested.
	RequestedCount *int64 `json:"requestedCount"`

	// Packs a list of calculated packages for the order.
	Packs []*OrderPack `json:"packs"`
}

type ConstraintsError struct {
	Msg string `json:"msg"`
}

func (e *ConstraintsError) Error() string {
	return fmt.Sprintf("constraints error: %s", e.Msg)
}

type InternalServerError struct {
	Msg string `json:"msg"`
}

func (e *InternalServerError) Error() string {
	return fmt.Sprintf("internal server error: %s", e.Msg)
}
