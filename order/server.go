package order

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"

	"github.com/Utkarsh-Anandani/microservice-go/account"
	"github.com/Utkarsh-Anandani/microservice-go/catalog"
	"github.com/Utkarsh-Anandani/microservice-go/order/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type grpcServer struct {
	pb.UnimplementedOrderServiceServer
	service       Service
	accountClient *account.Client
	catalogClient *catalog.Client
}

func ListenGRPC(s Service, accountURL, catalogURL string, port int) error {
	accountClient, err := account.NewClient(accountURL)
	if err != nil {
		return err
	}

	catalogClient, err := catalog.NewClient(catalogURL)
	if err != nil {
		accountClient.Close()
		return err
	}

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		accountClient.Close()
		catalogClient.Close()
		return err
	}

	serv := grpc.NewServer()
	pb.RegisterOrderServiceServer(serv, &grpcServer{
		pb.UnimplementedOrderServiceServer{},
		s,
		accountClient,
		catalogClient,
	})
	reflection.Register(serv)
	return serv.Serve(lis)
}

func (s *grpcServer) PostOrder(ctx context.Context, r *pb.PostOrderRequest) (*pb.PostOrderResponse, error) {
	_, err := s.accountClient.GetAccount(ctx, r.AccountId)
	if err != nil {
		log.Println("Error getting account:", err)
		return nil, errors.New("account not found")
	}

	productIDs := []string{}
	orderedProducts, err := s.catalogClient.GetProducts(ctx, 0, 0, "", productIDs)
	if err != nil {
		log.Println("Error getting products:", err)
		return nil, errors.New("products not found")
	}

	products := []OrderProducts{}
	for _, p := range orderedProducts {
		product := OrderProducts{
			ID: p.ID,
			Name: p.Name,
			Description: p.Description,
			Price: p.Price,
			Quantity: 0,
		}

		for _, rp := range r.Products {
			if rp.ProductId == p.ID {
				product.Quantity = rp.Quantity
				break
			}
		}

		if product.Quantity != 0 {
			products = append(products, product)
		}
	}

	order, err := s.service.PostOrder(ctx, r.AccountId, products)
	if err != nil {
		log.Println("Error posting order:", err)
		return nil, errors.New("Error posting order")
	}

	orderProto := &pb.Order{
		Id: order.ID,
		AccountId: order.AccountId,
		TotalPrice: order.TotalPrice,
		Products: []*pb.Order_OrderProduct{},
	}

	orderProto.CreatedAt, _ = order.CreatedAt.MarshalBinary()

	for _, p := range order.Products {
		orderProto.Products = append(orderProto.Products, &pb.Order_OrderProduct{
			Id: p.ID,
			Name: p.Name,
			Description: p.Description,
			Quantity: p.Quantity,
			Price: p.Price,
		})
	}

	return &pb.PostOrderResponse{
		Order: orderProto,
	}, nil
}

func (s *grpcServer) GetOrdersForAccount(ctx context.Context, r *pb.GetOrdersForAccountRequest) (*pb.GetOrdersForAccountResponse, error) {
	accountOrders, err := s.service.GetOrdersForAccount(ctx, r.AccountId)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	productIDMap := map[string]bool{}

	for _, o := range accountOrders {
		for _, p := range o.Products {
			productIDMap[p.ID] = true
		}
	}

	productIDs := []string{}

	for id := range productIDMap {
		productIDs = append(productIDs, id)
	}

	products, err := s.catalogClient.GetProducts(ctx, 0, 0, "", productIDs)
	if err != nil {
		log.Println("Error getting account products: ", err)
		return nil, errors.New("Error getting account products")
	}

	orders := []*pb.Order{}
	for _, o := range accountOrders {
		op := &pb.Order{
			Id: o.ID,
			AccountId: o.AccountId,
			TotalPrice: o.TotalPrice,
			Products: []*pb.Order_OrderProduct{},
		}
		op.CreatedAt, _ = o.CreatedAt.MarshalBinary()

		for _, product := range o.Products {
			for _, p := range products {
				product.Name = p.Name
				product.Description = p.Description
				product.Price = p.Price
				break
			}

			op.Products = append(op.Products, &pb.Order_OrderProduct{
				Id: product.ID,
				Description: product.Description,
				Name: product.Name,
				Price: product.Price,
				Quantity: product.Quantity,
			})
		}
		orders = append(orders, op)
	}
	return &pb.GetOrdersForAccountResponse{ Orders: orders }, nil
}