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

func (zone Zone) Valid() bool { return rateFor(zone).base > 0 }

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

	rate := rateFor(zone)
	if rate.base == 0 {
		return 0, fmt.Errorf("неизвестная зона доставки: %q", zone)
	}
	if rate.freeFrom > 0 && total >= rate.freeFrom {
		return 0, nil
	}

	const includedGrams = 5000
	if grams <= includedGrams {
		return rate.base, nil
	}
	excess := grams - includedGrams
	startedKilograms := (excess-1)/1000 + 1
	return rate.base + startedKilograms*50, nil
}

type deliveryRate struct {
	base     int64
	freeFrom int64
}

func rateFor(zone Zone) deliveryRate {
	switch zone {
	case Local:
		return deliveryRate{base: 300, freeFrom: 5000}
	case Regional:
		return deliveryRate{base: 500, freeFrom: 8000}
	case Remote:
		return deliveryRate{base: 800}
	default:
		return deliveryRate{}
	}
}
