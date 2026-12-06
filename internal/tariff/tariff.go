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

func Eligibility(grams int64, pickupOnly bool) RefusalCode {
	switch {
	case grams < 1:
		return InvalidWeight
	case grams > 30000:
		return Overweight
	case pickupOnly:
		return PickupOnly
	default:
		return ""
	}
}

func Price(zone Zone, total, grams int64) (int64, error) {
	if refusal := Eligibility(grams, false); refusal != "" {
		return 0, fmt.Errorf("недопустимый вес %d г: %s", grams, refusal)
	}

	const includedGrams = 5000
	excess := grams - includedGrams
	var fee int64
	if excess > 0 {
		fee = ((excess-1)/1000 + 1) * 50
	}

	switch zone {
	case Local:
		if total >= 5000 {
			return 0, nil
		}
		return 300 + fee, nil
	case Regional:
		if total >= 8000 {
			return 0, nil
		}
		return 500 + fee, nil
	case Remote:
		return 800 + fee, nil
	default:
		return 0, fmt.Errorf("неизвестная зона доставки: %q", zone)
	}
}
