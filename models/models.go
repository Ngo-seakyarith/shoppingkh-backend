package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	FirstName   string    `json:"first_name" gorm:"column:first_name"`
	LastName    string    `json:"last_name" gorm:"column:last_name"`
	Username    string    `json:"username"`
	Role        string    `json:"role" gorm:"default:user"`
	PhoneNumber string    `json:"phone_number" gorm:"column:phone_number"`
	StoreID     *int      `json:"store_id" gorm:"column:store_id"`
	Store       Store     `json:"store,omitempty" gorm:"foreignKey:StoreID"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
}

// Store represents a store in the system
type Store struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Address     string    `json:"address"`
	City        string    `json:"city"`
	State       string    `json:"state"`
	ZipCode     string    `json:"zip_code" gorm:"column:zip_code"`
	Country     string    `json:"country" gorm:"default:Cambodia"`
	PhoneNumber string    `json:"phone_number" gorm:"column:phone_number"`
	Email       string    `json:"email"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	IsActive    bool      `json:"is_active" gorm:"column:is_active;default:true"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at"`
	Users       []User    `json:"users,omitempty" gorm:"foreignKey:StoreID"`
	Products    []Product `json:"products,omitempty" gorm:"foreignKey:StoreID"`
}

// Product represents a product in the system
type Product struct {
	ID          int       `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock" gorm:"default:0"`
	ImageURL    string    `json:"image_url" gorm:"column:image_url"`
	Category    string    `json:"category"`
	StoreID     int       `json:"store_id" gorm:"column:store_id"`
	Store       Store     `json:"store,omitempty" gorm:"foreignKey:StoreID"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
}

// Order represents an order in the system
type Order struct {
	ID             int         `json:"id" gorm:"primaryKey"`
	UserID         int64       `json:"user_id" gorm:"column:user_id"`
	User           User        `json:"user,omitempty" gorm:"foreignKey:UserID"`
	StoreID        int         `json:"store_id" gorm:"column:store_id"`
	Store          Store       `json:"store,omitempty" gorm:"foreignKey:StoreID"`
	Total          float64     `json:"total"`
	Status         string      `json:"status" gorm:"default:pending"`
	PaymentMethod  string      `json:"payment_method" gorm:"column:payment_method;default:cash"`
	DeliveryLat    *float64    `json:"delivery_lat" gorm:"column:delivery_lat"`
	DeliveryLng    *float64    `json:"delivery_lng" gorm:"column:delivery_lng"`
	DeliveryNotes  string      `json:"delivery_notes" gorm:"column:delivery_notes"`
	PhoneNumber    string      `json:"phone_number" gorm:"column:phone_number"`
	DriverID       *int64      `json:"driver_id" gorm:"column:driver_id"`
	Driver         User        `json:"driver,omitempty" gorm:"foreignKey:DriverID"`
	CreatedAt      time.Time   `json:"created_at" gorm:"column:created_at"`
	OrderItems     []OrderItem `json:"order_items,omitempty" gorm:"foreignKey:OrderID"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        int     `json:"id" gorm:"primaryKey"`
	OrderID   int     `json:"order_id" gorm:"column:order_id"`
	Order     Order   `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	ProductID int     `json:"product_id" gorm:"column:product_id"`
	Product   Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

// CartItem represents an item in a user's cart
type CartItem struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	UserID    int64     `json:"user_id" gorm:"column:user_id"`
	User      User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	ProductID int       `json:"product_id" gorm:"column:product_id"`
	Product   Product   `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	StoreID   int       `json:"store_id" gorm:"column:store_id"`
	Store     Store     `json:"store,omitempty" gorm:"foreignKey:StoreID"`
	Quantity  int       `json:"quantity" gorm:"default:1"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

// Database represents the database connection
type Database struct {
	DB *gorm.DB
}