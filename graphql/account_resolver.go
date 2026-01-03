package main

import (
	"context"
	"log"
	"time"
)

type accountResolver struct {
	server *Server
}

func (r *accountResolver) Orders(ctx context.Context, obj *Account) ([]*Order, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	orderList, err := r.server.orderClient.GetOrdersForAccount(ctx, obj.ID)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	orders := []*Order{}
	for _, o := range orderList {
		newOrder := &Order{
			ID: o.ID,
			CreatedAt: &o.CreatedAt,
			TotalPrice: o.TotalPrice,
		}

		products := []*OrderedProduct{}
		for _, p := range o.Products {
			products = append(products, &OrderedProduct{
				ID: p.ID,
				Name: p.Name,
				Description: p.Description,
				Price: p.Price,
				Quantity: int(p.Quantity),
			})
		}

		newOrder.Products = products
		orders = append(orders, newOrder)
	}

	return orders, nil
}