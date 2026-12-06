package delivery

import (
	"context"
	"errors"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/tariff"
)

const PickupOnly = "PICKUP_ONLY"

type Zone = tariff.Zone
type RefusalCode = tariff.RefusalCode

const (
	Local                = tariff.Local
	Regional             = tariff.Regional
	Remote               = tariff.Remote
	RefusalInvalidWeight = tariff.InvalidWeight
	RefusalOverweight    = tariff.Overweight
	RefusalPickupOnly    = tariff.PickupOnly
)

type Item struct {
	Status string `json:"status"`
}

type Order struct {
	ID          string `json:"order_id"`
	Total       int64  `json:"order_total"`
	WeightGrams int64  `json:"weight_g"`
	Address     string `json:"delivery_address"`
	Items       []Item `json:"items"`
}

type OrderStore interface {
	FindOrder(ctx context.Context, id string) (Order, bool, error)
}

type GeoService interface {
	LookupZone(ctx context.Context, address string) (Zone, error)
}

var (
	ErrNotImplemented = errors.New("delivery: not implemented")
	ErrOrderNotFound  = errors.New("order not found")
	ErrGeoUnavailable = errors.New("zone classification unavailable")
)

type Offer struct {
	Zone         Zone
	WeightGrams  int64
	DeliveryCost int64
}

type Refusal struct {
	Code   RefusalCode `json:"reason_code"`
	Reason string      `json:"reason"`
}

type Quote struct {
	OrderID string
	Offer   *Offer
	Refusal *Refusal
}

type Service struct {
	orders OrderStore
	geo    GeoService
}

func NewService(orders OrderStore, geo GeoService) *Service {
	return &Service{orders: orders, geo: geo}
}

func (s *Service) QuoteDelivery(ctx context.Context, id string) (Quote, error) {
	return Quote{}, ErrNotImplemented
}
