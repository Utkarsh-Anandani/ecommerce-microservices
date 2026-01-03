package order

import (
	"context"
	"time"

	"github.com/segmentio/ksuid"
)

type Service interface {
	PostOrder(ctx context.Context, accountId string, products []OrderProducts) (*Order, error)
	GetOrdersForAccount(ctx context.Context, accountId string) ([]Order, error)
}

type Order struct {
	ID         string    `json:"id"`
	AccountId  string    `json:"account_id"`
	CreatedAt  time.Time `json:"created_at"`
	TotalPrice float64   `json:"total_price"`
	Products   []OrderProducts
}

type OrderProducts struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    uint32  `json:"quantity"`
}

type orderService struct {
	repository Repository
}

func NewOrderService(r Repository) Service {
	return &orderService{r}
}

func (s *orderService) PostOrder(ctx context.Context, accountId string, products []OrderProducts) (*Order, error) {
	o := &Order{
		ID: ksuid.New().String(),
		CreatedAt: time.Now().UTC(),
		Products: products,
		AccountId: accountId,
		TotalPrice: 0.0,
	}

	for _, p := range products {
		o.TotalPrice += p.Price * float64(p.Quantity)
	}

	err := s.repository.PutOrder(ctx, *o)
	if err != nil {
		return nil, err
	}

	return o, nil
}

func (s *orderService) GetOrdersForAccount(ctx context.Context, accountId string) ([]Order, error) {
	return s.repository.GetOrdersForAccount(ctx, accountId)
}