package tariff

import "testing"

func TestU2FreeDeliveryThresholds(t *testing.T) {
	cases := []struct {
		name  string
		zone  Zone
		total int64
		want  int64
	}{
		{"local-below", Local, 4999, 300},
		{"local-at-threshold", Local, 5000, 0},
		{"regional-below", Regional, 7999, 500},
		{"regional-at-threshold", Regional, 8000, 0},
		{"remote-paid", Remote, 10000, 800},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cost, err := Price(tc.zone, tc.total, 4000)
			if err != nil || cost != tc.want {
				t.Errorf("цена при сумме %d: получено %d, %v; ожидается %d без ошибки", tc.total, cost, err, tc.want)
			}
		})
	}
}
