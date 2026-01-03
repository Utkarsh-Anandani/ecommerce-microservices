package order

import (
	"context"
	"time"

	"github.com/Utkarsh-Anandani/microservice-go/order/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	service pb.OrderServiceClient
}

func NewClient(url string) (*Client, error) {
	conn, err := grpc.Dial(url, grpc.WithTransportCredentials(insecure.NewCredentials()),)
	if err != nil {
		return nil, err
	}

	c := pb.NewOrderServiceClient(conn)
	return &Client{conn, c}, nil
}

func (c *Client) Close() {
	c.conn.Close()
}

func (c *Client) PostOrder(ctx context.Context, accountId string, products []OrderProducts) (*Order, error) {
	protoProducts := []*pb.PostOrderRequest_OrderProduct{}

	for _, p := range products {
		protoProducts = append(protoProducts, &pb.PostOrderRequest_OrderProduct{
			ProductId: p.ID,
			Quantity: p.Quantity,
		})
	}

	r, err := c.service.PostOrder(ctx, &pb.PostOrderRequest{
		AccountId: accountId,
		Products: protoProducts,
	})

	if err != nil {
		return nil, err
	}

	newOrder := r.Order
	newOrderCreatedAt := time.Time{}
	newOrderCreatedAt.UnmarshalBinary(newOrder.CreatedAt)

	return &Order{
		ID: newOrder.Id,
		AccountId: newOrder.AccountId,
		TotalPrice: newOrder.TotalPrice,
		Products: products,
		CreatedAt: newOrderCreatedAt,
	}, nil
}

func (c *Client) GetOrdersForAccount(ctx context.Context, accountId string) ([]Order, error) {
	r, err := c.service.GetOrdersForAccount(ctx, &pb.GetOrdersForAccountRequest{
		AccountId: accountId,
	})

	if err != nil {
		return nil, err
	}

	orders := []Order{}
	for _, o := range r.Orders {
		newOrder := Order{
			ID: o.Id,
			AccountId: o.AccountId,
			TotalPrice: o.TotalPrice,
		}
		newOrder.CreatedAt = time.Time{}
		newOrder.CreatedAt.UnmarshalBinary(o.CreatedAt)
		
		products := []OrderProducts{}

		for _, p := range o.Products {
			newProduct := OrderProducts{
				ID: p.Id,
				Name: p.Name,
				Description: p.Description,
				Price: p.Price,
				Quantity: p.Quantity,
			}

			products = append(products, newProduct)
		}

		newOrder.Products = products
		orders = append(orders, newOrder)
	}

	return orders, nil
}