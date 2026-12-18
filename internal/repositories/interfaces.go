package repositories

import (
	"github.com/Ryan7557/go-shop/internal/models"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	GetByEmail(email string) (*models.User, error)
	GetByID(id uint) (*models.User, error)
	GetByEmailAndActive(email string, isActive bool) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id uint) error

	CreateRefreshToken(token *models.RefreshToken) error
	GetValidRefreshToken(token string) (*models.RefreshToken, error)
	DeleteRefreshToken(token string) error
	DeleteRefreshTokenByID(id uint) error
}

type CartRepositoryInterface interface {
	GetByUserID(userID uint) (*models.Cart, error)
	Create(cart *models.Cart) error
	Update(cart *models.Cart) error
	Delete(id uint) error
	GetByUserIDWithItems(userID uint) (*models.Cart, error)
	WithTx(tx *gorm.DB) CartRepositoryInterface
	ClearItems(cartID uint) error
}

type OrderRepositoryInterface interface {
	Create(order *models.Order) error
	GetOrderByID(id uint) (*models.Order, error)
	GetOrdersByUserID(id uint, page, limit int) ([]models.Order, int64, error)
	GetByIDAndUserID(orderID, userID uint) (*models.Order, error)

	Transaction(fn func(tx *gorm.DB) error) error
	WithTx(tx *gorm.DB) OrderRepositoryInterface
}

type ProductRepositoryInterface interface {
	Update(product *models.Product) error
	WithTx(tx *gorm.DB) ProductRepositoryInterface
}
