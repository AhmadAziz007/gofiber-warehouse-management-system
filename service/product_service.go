package service

import (
	"errors"
	"fmt"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"math"
	"strings"
	"time"
	"warehouse-management-system/models"
)

type ProductService struct {
	db       *gorm.DB
	validate *validator.Validate
}

func NewProductService(db *gorm.DB) *ProductService {
	return &ProductService{
		db:       db,
		validate: validator.New(),
	}
}

func (s *ProductService) AllProduct(page int, status string, lowStock bool) fiber.Map {
	limit := 5
	offset := (page - 1) * limit
	var products []models.Product

	query := s.db.Model(&models.Product{})

	if status != "" {
		upperStatus := strings.ToUpper(status)
		query = query.Where("UPPER(status) = ?", upperStatus)
	}
	if lowStock {
		query = query.Where("stock < 5")
	}

	var total int64
	query.Count(&total)
	query.Offset(offset).Limit(limit).Find(&products)

	for i := range products {
		if products[i].Stock > 0 {
			products[i].Status = "active"
		} else {
			products[i].Status = "inactive"
		}
	}
	lastPage := math.Ceil(float64(total) / float64(limit))
	return fiber.Map{
		"data": products,
		"meta": fiber.Map{
			"total": total,
			"page": page,
			"last_page":
			lastPage,
		},
	}
}

func (s *ProductService) CreateProduct(product *models.Product) error {
	if product.Barcode == "" {
		product.Barcode = generateBarcode()
	}

	if product.Stock > 0 {
		product.Status = "active"
	} else {
		product.Status = "inactive"
	}

	if err := s.validate.Struct(product); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	var count int64
	s.db.Model(&models.Product{}).Where("barcode = ?", product.Barcode).Count(&count)
	if count > 0 {
		return errors.New("barcode must be unique")
	}

	return s.db.Create(product).Error
}

func (s *ProductService) GetProduct(id uint) (models.Product, error) {
	var product models.Product
	result := s.db.First(&product, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.Product{}, errors.New("product not found")
	}
	return product, result.Error
}

func (s *ProductService) UpdateProduct(id uint, updatedProduct *models.Product) error {
	var existing models.Product
	if err := s.db.First(&existing, id).Error; err != nil {
		return err
	}

	if updatedProduct.Stock > 0 {
		updatedProduct.Status = "active"
	} else {
		updatedProduct.Status = "inactive"
	}

	if err := s.validate.Struct(updatedProduct); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if updatedProduct.Barcode != existing.Barcode {
		var count int64
		s.db.Model(&models.Product{}).
			Where("barcode = ? AND id != ?", updatedProduct.Barcode, id).
			Count(&count)
		if count > 0 {
			return errors.New("barcode must be unique")
		}
	}

	return s.db.Model(&existing).Updates(updatedProduct).Error
}

func (s *ProductService) DeleteProduct(id uint) error {
	result := s.db.Delete(&models.Product{}, id)
	if result.RowsAffected == 0 {
		return errors.New("product not found")
	}
	return result.Error
}

func generateBarcode() string {
	return fmt.Sprintf("BRC-%d", time.Now().UnixNano()%1000000000)
}