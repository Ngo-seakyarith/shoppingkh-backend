package handlers

import (
	"net/http"
	"strconv"

	"telegram-mini-app/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CartHandler handles cart-related operations
type CartHandler struct {
	db *gorm.DB
}

// NewCartHandler creates a new cart handler
func NewCartHandler(db *gorm.DB) *CartHandler {
	return &CartHandler{db: db}
}

// GetCartItems retrieves all cart items
func (h *CartHandler) GetCartItems(c *gin.Context) {
	var cartItems []models.CartItem
	if err := h.db.Preload("User").Preload("Product").Preload("Store").Find(&cartItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve cart items"})
		return
	}
	c.JSON(http.StatusOK, cartItems)
}

// GetCartItem retrieves a cart item by ID
func (h *CartHandler) GetCartItem(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart item ID"})
		return
	}

	var cartItem models.CartItem
	if err := h.db.Preload("User").Preload("Product").Preload("Store").First(&cartItem, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cart item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve cart item"})
		return
	}

	c.JSON(http.StatusOK, cartItem)
}

// GetCartItemsByUser retrieves cart items by user ID
func (h *CartHandler) GetCartItemsByUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var cartItems []models.CartItem
	if err := h.db.Where("user_id = ?", userID).Preload("User").Preload("Product").Preload("Store").Find(&cartItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve cart items"})
		return
	}

	c.JSON(http.StatusOK, cartItems)
}

// AddToCart adds an item to the cart
func (h *CartHandler) AddToCart(c *gin.Context) {
	var cartItem models.CartItem
	if err := c.ShouldBindJSON(&cartItem); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if item already exists in cart
	var existingItem models.CartItem
	result := h.db.Where("user_id = ? AND product_id = ?", cartItem.UserID, cartItem.ProductID).First(&existingItem)

	if result.Error == nil {
		// Update quantity if item exists
		existingItem.Quantity += cartItem.Quantity
		if err := h.db.Save(&existingItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
			return
		}
		// Load complete cart item information
		h.db.Preload("User").Preload("Product").Preload("Store").First(&existingItem, existingItem.ID)
		c.JSON(http.StatusOK, existingItem)
		return
	} else if result.Error == gorm.ErrRecordNotFound {
		// Create new cart item if it doesn't exist
		if err := h.db.Create(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add item to cart"})
			return
		}
		// Load complete cart item information
		h.db.Preload("User").Preload("Product").Preload("Store").First(&cartItem, cartItem.ID)
		c.JSON(http.StatusCreated, cartItem)
		return
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check cart"})
		return
	}
}

// UpdateCartItem updates a cart item
func (h *CartHandler) UpdateCartItem(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart item ID"})
		return
	}

	var cartItem models.CartItem
	if err := h.db.First(&cartItem, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Cart item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve cart item"})
		return
	}

	var updateData models.CartItem
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.Model(&cartItem).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update cart item"})
		return
	}

	// Load complete cart item information
	h.db.Preload("User").Preload("Product").Preload("Store").First(&cartItem, cartItem.ID)

	c.JSON(http.StatusOK, cartItem)
}

// RemoveFromCart removes an item from the cart
func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cart item ID"})
		return
	}

	if err := h.db.Delete(&models.CartItem{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove item from cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item removed from cart successfully"})
}

// ClearCart clears all items from a user's cart
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.db.Where("user_id = ?", userID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear cart"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared successfully"})
}