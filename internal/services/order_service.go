package services

import (
	"errors"
	"fmt"

	"github.com/Ryan7557/go-shop/internal/dto"
	"github.com/Ryan7557/go-shop/internal/models"
	"github.com/Ryan7557/go-shop/internal/repositories"
	"github.com/Ryan7557/go-shop/internal/utils"
	"gorm.io/gorm"
)

var _ CartServiceInterface = (*CartService)(nil)

type OrderService struct {
	orderRepo   repositories.OrderRepositoryInterface
	cartRepo    repositories.CartRepositoryInterface
	productRepo repositories.ProductRepositoryInterface
}

func NewOrderService(
	db *gorm.DB,
	orderRepo repositories.OrderRepositoryInterface,
	cartRepo repositories.CartRepositoryInterface,
	productRepo repositories.ProductRepositoryInterface,
) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *OrderService) CreateOrder(userID uint) (*dto.OrderResponse, error) {
	var orderResponse *dto.OrderResponse

	err := s.orderRepo.Transaction(func(tx *gorm.DB) error {

		txCartRepo := s.cartRepo.WithTx(tx)
		txProductRepo := s.productRepo.WithTx(tx)

		cart, err := txCartRepo.GetByUserIDWithItems(userID)
		if err != nil {
			return errors.New("cart not found")
		}

		if len(cart.CartItems) == 0 {
			return errors.New("cart is empty")
		}

		// Calculate total and validate stock
		var totalAmount float64
		var orderItems []models.OrderItem
		for i := range cart.CartItems {
			cartItem := &cart.CartItems[i]

			if cartItem.Product.Stock < cartItem.Quantity {
				return fmt.Errorf("insufficient stock for product: %s", cartItem.Product.Name)
			}

			itemTotal := float64(cartItem.Quantity) * cartItem.Product.Price
			totalAmount += itemTotal

			orderItems = append(orderItems, models.OrderItem{
				ProductID: cartItem.ProductID,
				Quantity:  cartItem.Quantity,
				Price:     cartItem.Product.Price,
			})

			// Update product stock
			cartItem.Product.Stock -= cartItem.Quantity
			if err := txProductRepo.Update(&cartItem.Product); err != nil {
				return err
			}

		}

		txOrderRepo := s.orderRepo.WithTx(tx)

		// Create order
		order := models.Order{
			UserID:      userID,
			Status:      models.OrderStatusPending,
			TotalAmount: totalAmount,
			OrderItems:  orderItems,
		}

		if err := txOrderRepo.Create(&order); err != nil {
			return err
		}

		// Clear cart
		if err := txCartRepo.ClearItems(cart.ID); err != nil {
			return err
		}

		createdOrder, err := txOrderRepo.GetOrderByID(order.ID)
		if err != nil {
			return err
		}

		response := s.convertToOrderResponse(createdOrder)
		orderResponse = &response

		return nil // Transaction successful
	})

	if err != nil {
		return nil, err
	}

	return orderResponse, nil

}

func (s *OrderService) GetOrders(userID uint, page, limit int) ([]dto.OrderResponse, *utils.PaginationMeta, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	orders, total, err := s.orderRepo.GetOrdersByUserID(userID, page, limit)
	if err != nil {
		return nil, nil, err
	}

	response := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		order := &orders[i]
		response[i] = s.convertToOrderResponse(order)
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	meta := &utils.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}

	return response, meta, nil
}

func (s *OrderService) GetOrder(userID, orderID uint) (*dto.OrderResponse, error) {
	order, err := s.orderRepo.GetByIDAndUserID(orderID, userID)
	if err != nil {
		return nil, err
	}

	response := s.convertToOrderResponse(order)

	return &response, nil
}

// func (s *OrderService) getOrderResponse(tx *gorm.DB, orderID uint) (*dto.OrderResponse, error) {
// 	var order models.Order
// 	if err := tx.Preload("OrderItems.Product.Category").First(&order, orderID).Error; err != nil {
// 		return nil, err
// 	}

// 	response := s.convertToOrderResponse(&order)

// 	return &response, nil
// }

func (s *OrderService) convertToOrderResponse(order *models.Order) dto.OrderResponse {
	orderItems := make([]dto.OrderItemResponse, len(order.OrderItems))
	for i := range order.OrderItems {
		item := order.OrderItems[i]

		orderItems[i] = dto.OrderItemResponse{
			ID: item.ID,
			Product: dto.ProductResponse{
				ID:          item.Product.ID,
				CategoryID:  item.Product.CategoryID,
				Name:        item.Product.Name,
				Description: item.Product.Description,
				Price:       item.Product.Price,
				Stock:       item.Product.Stock,
				SKU:         item.Product.SKU,
				IsActive:    item.Product.IsActive,
				Category: dto.CategoryResponse{
					ID:          item.Product.Category.ID,
					Name:        item.Product.Category.Name,
					Description: item.Product.Category.Description,
					IsActive:    item.Product.Category.IsActive,
				},
			},
			Quantity:  item.Quantity,
			Price:     item.Price,
			CreatedAt: item.CreatedAt,
		}
	}

	return dto.OrderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount,
		OrderItems:  orderItems,
		CreatedAt:   order.CreatedAt,
		UpdatedAt:   order.UpdatedAt,
	}
}
