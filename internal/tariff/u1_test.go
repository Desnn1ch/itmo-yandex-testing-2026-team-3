package tariff

import "testing"

func TestU1BasePrices(t *testing.T) {
	for _, tc := range []struct {
		zone Zone
		want int64
	}{
		{Local, 300},
		{Regional, 500},
		{Remote, 800},
	} {
		t.Run(string(tc.zone), func(t *testing.T) {
			cost, err := Price(tc.zone, 1000, 5000)
			if cost != tc.want || err != nil {
				t.Fatalf("базовая цена: получено %d, %v; ожидается %d без ошибки", cost, err, tc.want)
			}
			if !tc.zone.Valid() {
				t.Errorf("зона %q должна поддерживаться", tc.zone)
			}
		})
	}
}

func TestU1UnknownZone(t *testing.T) {
	zone := Zone("UNKNOWN")
	if zone.Valid() {
		t.Fatal("неизвестная зона признана допустимой")
	}
	if cost, err := Price(zone, 1000, 5000); cost != 0 || err == nil {
		t.Fatalf("неизвестная зона: получено %d, %v; ожидается ошибка без стоимости", cost, err)
	}
}
