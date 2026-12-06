package tariff

import (
	"strconv"
	"testing"
)

func TestU4EligibilityReasons(t *testing.T) {
	cases := []struct {
		name          string
		grams         int64
		hasPickupOnly bool
		want          RefusalCode
	}{
		{"negative", -1, false, InvalidWeight},
		{"zero", 0, false, InvalidWeight},
		{"minimum", 1, false, ""},
		{"maximum", 30000, false, ""},
		{"overweight", 30001, false, Overweight},
		{"pickup-only", 4000, true, PickupOnly},
		{"invalid-weight-before-pickup-only", 0, true, InvalidWeight},
		{"overweight-before-pickup-only", 30001, true, Overweight},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Eligibility(tc.grams, tc.hasPickupOnly); got != tc.want {
				t.Errorf("причина отказа: получено %q; ожидается %q", got, tc.want)
			}
		})
	}
}

func TestU4InvalidWeightsHaveNoPrice(t *testing.T) {
	for _, grams := range []int64{-1, 0, 30001} {
		t.Run(strconv.FormatInt(grams, 10), func(t *testing.T) {
			cost, err := Price(Local, 5000, grams)
			if cost != 0 || err == nil {
				t.Errorf("цена при %d г: получено %d, %v; ожидается ошибка без стоимости", grams, cost, err)
			}
		})
	}
}
