package tariff

import "fmt"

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

func (zone Zone) Valid() bool { return zone == Local || zone == Regional || zone == Remote }

func Eligibility(grams int64, pickupOnly bool) RefusalCode { return "" }

func Price(zone Zone, total, grams int64) (int64, error) {
	switch zone {
	case Local:
		if total >= 5000 {
			return 0, nil
		}
		return 300, nil
	case Regional:
		if total >= 8000 {
			return 0, nil
		}
		return 500, nil
	case Remote:
		return 800, nil
	default:
		return 0, fmt.Errorf("неизвестная зона доставки: %q", zone)
	}
}
