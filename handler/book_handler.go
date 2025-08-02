package handler

import (
	"github.com/Nuttapong14/web-service/model"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func CreateBookHandler(c *fiber.Ctx, db *gorm.DB) error {
	userID := c.Locals("user_id").(float64)

	// Try to parse an array of books first
	var books []model.Book
	if err := c.BodyParser(&books); err == nil && len(books) > 0 {
		for i := range books {
			books[i].UserID = uint(userID)
		}
		if err := db.Create(&books).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		return c.Status(fiber.StatusCreated).JSON(books)
	}

	// Fallback: try parsing a single book
	var book model.Book
	if err := c.BodyParser(&book); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request body")
	}
	book.UserID = uint(userID)

	if err := db.Create(&book).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(book)
}

func GetBookHandler(c *fiber.Ctx, db *gorm.DB) error {
	var book model.Book
	if err := db.First(&book, c.Params("id")).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("Book not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	// Check if the user owns the book
	userID := c.Locals("user_id").(float64)
	if book.UserID != uint(userID) {
		return c.Status(fiber.StatusForbidden).SendString("You are not authorized to view this book")
	}

	return c.JSON(book)
}

func GetBooksHandler(c *fiber.Ctx, db *gorm.DB) error {
	var books []model.Book
	userID, ok := c.Locals("user_id").(float64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).SendString("Invalid token")
	}
	if err := db.Where("user_id = ?", uint(userID)).Find(&books).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	return c.JSON(books)
}

func UpdateBookHandler(c *fiber.Ctx, db *gorm.DB) error {
	var book model.Book
	id := c.Params("id")
	if err := db.First(&book, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("Book not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	// Check if the user owns the book
	userID := c.Locals("user_id").(float64)
	if book.UserID != uint(userID) {
		return c.Status(fiber.StatusForbidden).SendString("You are not authorized to update this book")
	}

	var updatedData model.Book
	if err := c.BodyParser(&updatedData); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}

	// Only update fields that are non-zero
	if err := db.Model(&book).Updates(updatedData).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return c.JSON(book)
}

func DeleteBookHandler(c *fiber.Ctx, db *gorm.DB) error {
	var book model.Book
	if err := db.First(&book, c.Params("id")).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("Book not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	// Check if the user owns the book
	userID := c.Locals("user_id").(float64)
	if book.UserID != uint(userID) {
		return c.Status(fiber.StatusForbidden).SendString("You are not authorized to delete this book")
	}

	if err := db.Delete(&book).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return c.SendString("Book successfully deleted")
}
