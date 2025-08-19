package service

import (
	"warehouse-management-system/models"

	"gorm.io/gorm"
)

type DashboardService struct {
	db *gorm.DB
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

func (s *DashboardService) GetDashboardData() (map[string]interface{}, error) {
	var totalStock float64
	if err := s.db.Model(&models.Product{}).
		Select("COALESCE(SUM(stock),0)").
		Scan(&totalStock).Error; err != nil {
		return nil, err
	}

	var totalProducts int64
	if err := s.db.Model(&models.Product{}).
		Count(&totalProducts).Error; err != nil {
		return nil, err
	}

	var productsLimitStock []models.Product
	if err := s.db.Where("stock <= ?", 10).
		Find(&productsLimitStock).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_stock":          totalStock,
		"total_products":       totalProducts,
		"products_limit_stock": productsLimitStock,
	}, nil
}
