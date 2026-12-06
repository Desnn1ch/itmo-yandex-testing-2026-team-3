package tariff

import (
	"strconv"
	"testing"
)

func TestU3StartedKilograms(t *testing.T) {
	cases := []struct {
		grams int64
		want  int64
	}{
		{5000, 300},
		{5001, 350},
		{5100, 350},
		{6000, 350},
		{6100, 400},
		{30000, 1550},
	}
	for _, tc := range cases {
		t.Run(strconv.FormatInt(tc.grams, 10), func(t *testing.T) {
			cost, err := Price(Local, 1000, tc.grams)
			if err != nil || cost != tc.want {
				t.Errorf("цена при %d г: получено %d, %v; ожидается %d без ошибки", tc.grams, cost, err, tc.want)
			}
		})
	}
}

func TestU3FreeDeliveryIncludesWeightSurcharge(t *testing.T) {
	cost, err := Price(Regional, 8000, 6100)
	if err != nil || cost != 0 {
		t.Fatalf("бесплатная доставка с доплатой за вес: получено %d, %v; ожидается 0 без ошибки", cost, err)
	}
}
