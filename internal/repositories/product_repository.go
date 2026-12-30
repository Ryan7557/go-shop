package repositories

import (
	"github.com/Ryan7557/go-shop/internal/models"
	"gorm.io/gorm"
)

type ProductWithRank struct {
	models.Product
	Rank float32 `gorm:"column:rank"`
}

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) Create(product *models.Product) error {
	return r.db.Create(product).Error
}

func (r *ProductRepository) Update(product *models.Product) error {
	return r.db.Model(product).
		Select("CategoryID", "Name", "Description", "Price", "Stock", "SKU", "IsActive").
		Updates(product).Error
}

func (r *ProductRepository) GetByID(id uint) (*models.Product, error) {
	var product models.Product
	if err := r.db.Preload("Category").Preload("Images").First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) GetActivePaginated(page, limit int) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	if err := r.db.Model(&models.Product{}).Where("is_active = ?", true).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := r.db.Preload("Category").Preload("Images").
		Where("is_active = ?", true).
		Offset(offset).Limit(limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&models.Product{}, id).Error
}

func (r *ProductRepository) CountImages(productID uint) (int64, error) {
	var count int64

	err := r.db.Model(&models.ProductImage{}).Where("product_id = ?", productID).Count(&count).Error
	return count, err
}

func (r *ProductRepository) CreateImage(image *models.ProductImage) error {
	return r.db.Create(&image).Error
}

func (r *ProductRepository) SearchProducts(query string, page, limit int, categoryID *uint, minPrice, maxPrice *float64) ([]ProductWithRank, int64, error) {
	countQuery := r.db.Model(&models.Product{}).
		Where("search_vector @@ plainto_tsquery('english', ?)", query).
		Where("is_active = ?", true)

	searchQuery := r.db.Model(&models.Product{}).
		Select("products.*, ts_rank(search_vector, plainto_tsquery('english', ?)) AS rank", query).
		Where("search_vector @@ plainto_tsquery('english', ?)", query).
		Where("is_active = ?", true)

	if categoryID != nil {
		countQuery = countQuery.Where("category_id = ?", *categoryID)
		searchQuery = searchQuery.Where("category_id = ?", *categoryID)
	}

	if minPrice != nil {
		countQuery = countQuery.Where("price >= ?", *minPrice)
		searchQuery = searchQuery.Where("price >= ?", *minPrice)
	}

	if maxPrice != nil {
		countQuery = countQuery.Where("price <= ?", *maxPrice)
		searchQuery = searchQuery.Where("price <= ?", *maxPrice)
	}

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	var products []ProductWithRank

	if err := searchQuery.
		Order("rank DESC, created_at DESC").
		Preload("Category").
		Preload("Images").
		Offset(offset).
		Limit(limit).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *ProductRepository) WithTx(tx *gorm.DB) ProductRepositoryInterface {
	return &ProductRepository{db: tx}
}
