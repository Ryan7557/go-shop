package repositories

import (
	"github.com/Ryan7557/go-shop/internal/models"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Save(product).Error
}

func (r *ProductRepository) WithTx(tx *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{db: tx}
}