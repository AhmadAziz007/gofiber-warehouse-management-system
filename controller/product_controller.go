package controller

import (
	"net/http"
	"strconv"
	"warehouse-management-system/models"
	"warehouse-management-system/service"

	"github.com/gofiber/fiber/v2"
)

type ProductController struct {
	service *service.ProductService
}

func NewProductController(service *service.ProductService) *ProductController {
	return &ProductController{service: service}
}

func (c *ProductController) AllProduct(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))

	var requestBody struct {
		Status string `json:"status"`
	}

	if err := ctx.BodyParser(&requestBody); err != nil {
		requestBody.Status = ""
	}

	lowStock, _ := strconv.ParseBool(ctx.Query("low_stock", "false"))

	result := c.service.AllProduct(page, requestBody.Status, lowStock)

	return ctx.JSON(fiber.Map{
		"Code":   200,
		"Status": "OK",
		"Data":   result["data"],
		"Meta":   result["meta"],
	})
}


func (c *ProductController) CreateProduct(ctx *fiber.Ctx) error {
	var product models.Product
	if err := ctx.BodyParser(&product); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := c.service.CreateProduct(&product); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(product)
}

func (c *ProductController) GetProduct(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid product ID",
		})
	}

	product, err := c.service.GetProduct(uint(id))
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Product not found",
		})
	}

	return ctx.JSON(product)
}

func (c *ProductController) UpdateProduct(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid Product ID",
		})
	}

	var updatedProduct models.Product
	if err := ctx.BodyParser(&updatedProduct); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if err := c.service.UpdateProduct(uint(id), &updatedProduct); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{"message": "Product updated successfully"})
}

func (c *ProductController) DeleteProduct(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid Product ID",
		})
	}

	if err := c.service.DeleteProduct(uint(id)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete Product: " + err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{"message": "Product deleted successfully"})
}