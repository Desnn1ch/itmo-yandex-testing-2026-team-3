package geo

import (
	"context"
	"errors"
	"net/http"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/internal/tariff"
)

var ErrNotImplemented = errors.New("geo: not implemented")

type HTTP struct {
	endpoint string
	client   *http.Client
}

func NewHTTP(endpoint string, client *http.Client) (*HTTP, error) {
	return &HTTP{endpoint: endpoint, client: client}, nil
}

func (g *HTTP) LookupZone(ctx context.Context, address string) (tariff.Zone, error) {
	return "", ErrNotImplemented
}

type Static struct {
	zones map[string]tariff.Zone
}

func NewStatic(zones map[string]tariff.Zone) *Static { return &Static{zones: zones} }

func OpenStatic(path string) (*Static, error) { return nil, ErrNotImplemented }

func (g *Static) LookupZone(ctx context.Context, address string) (tariff.Zone, error) {
	return "", ErrNotImplemented
}
