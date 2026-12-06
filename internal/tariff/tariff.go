package tariff

import "errors"

type Zone string

const (
	Local    Zone = "LOCAL"
	Regional Zone = "REGIONAL"
	Remote   Zone = "REMOTE"
)

type RefusalCode string

const (
	InvalidWeight RefusalCode = "INVALID_WEIGHT"
	Overweight    RefusalCode = "OVERWEIGHT"
	PickupOnly    RefusalCode = "PICKUP_ONLY"
)

var ErrNotImplemented = errors.New("tariff: not implemented")

func (zone Zone) Valid() bool { return false }

func Eligibility(grams int64, pickupOnly bool) RefusalCode { return "" }

func Price(zone Zone, total, grams int64) (int64, error) { return 0, ErrNotImplemented }
