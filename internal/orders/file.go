package orders

import (
	"context"
	"errors"

	"github.com/PriestFaria/itmo-yandex-testing-2026-team-3/delivery"
)

var ErrNotImplemented = errors.New("orders: not implemented")

type FileStore struct{}

var _ delivery.OrderStore = (*FileStore)(nil)

func OpenFile(path string) (*FileStore, error) { return nil, ErrNotImplemented }

func (s *FileStore) FindOrder(ctx context.Context, id string) (delivery.Order, bool, error) {
	return delivery.Order{}, false, ErrNotImplemented
}
