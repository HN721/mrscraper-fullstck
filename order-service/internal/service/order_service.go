package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"order-services/internal/cache"
	"order-services/internal/domain"
	"order-services/internal/repository"
	"order-services/internal/transport/messaging"

	"github.com/google/uuid"
)

type OrderService interface {
	CreateOrder(ctx context.Context, productId string) (string, error)
	GetOrdersByProduct(ctx context.Context, productId string) ([]domain.Order, error)
	ProcessOrderBackground(ctx context.Context, orderID string) error
}

type orderService struct {
	repo        repository.OrderRepository
	cache       *cache.RedisClient
	mq          *messaging.RabbitMQ
	productBase string
	httpClient  *http.Client
}

type ProductResp struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Qty   int64   `json:"qty"`
}

func NewOrderService(repo repository.OrderRepository, c *cache.RedisClient, mq *messaging.RabbitMQ, productBase string) OrderService {
	return &orderService{
		repo:        repo,
		cache:       c,
		mq:          mq,
		productBase: productBase,
		httpClient:  &http.Client{Timeout: 3 * time.Second},
	}
}

func (s *orderService) fetchProduct(ctx context.Context, productId string) (*ProductResp, error) {
	key := "product:" + productId
	if v, err := s.cache.Get(ctx, key); err == nil {
		var p ProductResp
		if err := json.Unmarshal([]byte(v), &p); err == nil {
			return &p, nil
		}
	}
	// fetch from product-service
	url := fmt.Sprintf("%s/products/%s", s.productBase, productId)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, errors.New(string(body))
	}
	var p ProductResp
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	// cache product for short TTL
	b, _ := json.Marshal(p)
	_ = s.cache.Set(ctx, key, string(b), 30*time.Second)
	return &p, nil
}

func (s *orderService) CreateOrder(ctx context.Context, productId string) (string, error) {
	// 1) validate product exists and qty > 0
	p, err := s.fetchProduct(ctx, productId)
	if err != nil {
		return "", err
	}
	if p.Qty <= 0 {
		return "", errors.New("product out of stock")
	}

	// 2) create order with PENDING quickly
	id := uuid.New().String()
	ord := &domain.Order{
		ID:         id,
		ProductID:  productId,
		TotalPrice: int64(p.Price),
		Status:     domain.StatusPending,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, ord); err != nil {
		return "", err
	}

	// 3) publish order.created event
	_ = s.mq.Publish("order.created", map[string]interface{}{
		"orderId":    id,
		"productId":  productId,
		"totalPrice": p.Price,
		"createdAt":  ord.CreatedAt,
	})

	go func(orderId string) {
		_ = s.ProcessOrderBackground(context.Background(), orderId)
	}(id)

	return id, nil
}

func (s *orderService) GetOrdersByProduct(ctx context.Context, productId string) ([]domain.Order, error) {
	// read-through cache
	key := "orders:product:" + productId
	if v, err := s.cache.Get(ctx, key); err == nil {
		var list []domain.Order
		if err := json.Unmarshal([]byte(v), &list); err == nil {
			return list, nil
		}
	}
	list, err := s.repo.ListByProductID(ctx, productId)
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(list)
	_ = s.cache.Set(ctx, key, string(b), 10*time.Second)
	return list, nil
}

func (s *orderService) ProcessOrderBackground(ctx context.Context, orderID string) error {

	o, err := s.repo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}

	_ = s.repo.UpdateStatus(ctx, orderID, domain.StatusProcessing)

	pBefore, err := s.fetchProduct(ctx, o.ProductID)
	fmt.Println("before", pBefore, err)
	if pBefore.Qty > 0 {
		_ = s.repo.UpdateStatus(ctx, orderID, domain.StatusCompleted)
	} else {
		err = s.repo.UpdateStatus(ctx, orderID, domain.StatusFailed)
		fmt.Println("gagal2", err)

	}
	return nil
}
