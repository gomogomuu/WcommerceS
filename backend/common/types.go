package common

import (
	"slices"
	"time"
)

const (
	RoleAdmin = "admin"
	RoleBuyer = "buyer"
)

type User struct {
	ID string `json:"id"`

	Username     string    `json:"username"`
	PasswordHash string    `json:"passwordHash"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Product struct {
	ID       string `json:"id"`
	Category string `json:"productCategory"`

	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
	ImageURL    string `json:"imageUrl"`

	SellerID       string `json:"sellerId"`
	SellerUsername string `json:"sellerUsername"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

var Categories = []string{
	"elektronik",
	"fashion",
	"kecantikan",
	"makanan",
	"olahraga",
	"rumah-tangga",
}

func IsKnownCategory(category string) bool {
	return slices.Contains(Categories, category)
}

const (
	SortNewest    = "newest"
	SortPriceAsc  = "price-asc"
	SortPriceDesc = "price-desc"
	SortName      = "name"
)

type Transaction struct {
	ID string `json:"id"`

	BuyerID       string `json:"buyerId"`
	BuyerUsername string `json:"buyerUsername"`

	SellerIDs []string `json:"sellerIds"`

	ShippingAddress string `json:"shippingAddress"`
	Notes           string `json:"notes"`

	TotalAmount int64  `json:"totalAmount"`
	Status      string `json:"status"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	Items []Item `json:"items"`
}

type Item struct {
	ID            string `json:"id"`
	TransactionID string `json:"transactionId"`

	ProductID       string `json:"productId"`
	ProductName     string `json:"productName"`
	ProductImageURL string `json:"productImageUrl"`
	ProductCategory string `json:"productCategory"`
	SellerID        string `json:"sellerId"`

	PriceAtPurchase int64 `json:"priceAtPurchase"`
	Quantity        int   `json:"quantity"`
	Subtotal        int64 `json:"subtotal"`
}

const (
	StatusPending   = "pending"
	StatusPaid      = "paid"
	StatusShipped   = "shipped"
	StatusCompleted = "completed"
	StatusCancelled = "cancelled"
)

var Statuses = []string{
	StatusPending,
	StatusPaid,
	StatusShipped,
	StatusCompleted,
	StatusCancelled,
}

var allowedTransitions = map[string][]string{
	StatusPending:   {StatusPaid, StatusCancelled},
	StatusPaid:      {StatusShipped, StatusCancelled},
	StatusShipped:   {StatusCompleted},
	StatusCompleted: {},
	StatusCancelled: {},
}

func IsKnownStatus(status string) bool {
	return slices.Contains(Statuses, status)
}

func CanTransition(from string, to string) bool {
	return slices.Contains(allowedTransitions[from], to)
}
