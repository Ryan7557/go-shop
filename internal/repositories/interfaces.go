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

type CategoryRepositoryInterface interface {
	Create(category *models.Category) error
	GetActive() ([]models.Category, error)
	GetByID(id uint) (*models.Category, error)
	Update(category *models.Category) error
	Delete(id uint) error
}

type ProductRepositoryInterface interface {
	Create(product *models.Product) error
	GetByID(id uint) (*models.Product, error)
	GetActivePaginated(page, limit int) ([]models.Product, int64, error)
	Update(product *models.Product) error
	Delete(id uint) error
	CountImages(productID uint) (int64, error)
	CreateImage(image *models.ProductImage) error
	SearchProducts(query string, page, limit int, categoryID *uint, minPrice, maxPrice *float64) ([]ProductWithRank, int64, error)

	WithTx(tx *gorm.DB) ProductRepositoryInterface
}
