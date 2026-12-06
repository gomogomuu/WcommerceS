package transaction

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"wcommerce/common"
)

const (
	maxItemsPerOrder        = 20
	maxQuantityPerItem      = 100
	stockReservationRetries = 3
)

type checkoutItemRequest struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type checkoutRequest struct {
	ShippingAddress string                `json:"shippingAddress"`
	Notes           string                `json:"notes"`
	Items           []checkoutItemRequest `json:"items"`
}

type reservation struct {
	product  common.Product
	quantity int
}

func Checkout(w http.ResponseWriter, r *http.Request) {
	claims, ok := common.RequireAuth(r)
	if !ok {
		common.WriteError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	if claims.Role != common.RoleBuyer {
		common.WriteError(w, http.StatusForbidden, "only a buyer can check out")
		return
	}

	var input checkoutRequest

	if err := common.ReadJSON(w, r, &input); err != nil {
		common.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.ShippingAddress = common.CleanText(input.ShippingAddress)
	input.Notes = common.CleanText(input.Notes)

	if message := validateCheckout(input); message != "" {
		common.WriteError(w, http.StatusBadRequest, message)
		return
	}

	reservations, conflictMessage, err := reserveStock(r.Context(), input.Items)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to reserve product stock")
		return
	}

	if conflictMessage != "" {
		common.WriteError(w, http.StatusConflict, conflictMessage)
		return
	}

	now := time.Now().UTC()
	transactionID := uuid.NewString()

	items := make([]common.Item, 0, len(reservations))
	sellerIDs := make([]string, 0, len(reservations))

	var totalAmount int64

	for _, reserved := range reservations {
		subtotal := reserved.product.Price * int64(reserved.quantity)
		totalAmount += subtotal

		items = append(items, common.Item{
			ID:              uuid.NewString(),
			TransactionID:   transactionID,
			ProductID:       reserved.product.ID,
			ProductName:     reserved.product.Name,
			ProductImageURL: reserved.product.ImageURL,
			ProductCategory: reserved.product.Category,
			SellerID:        reserved.product.SellerID,
			PriceAtPurchase: reserved.product.Price,
			Quantity:        reserved.quantity,
			Subtotal:        subtotal,
		})

		if !slices.Contains(sellerIDs, reserved.product.SellerID) {
			sellerIDs = append(sellerIDs, reserved.product.SellerID)
		}
	}

	newTransaction := common.Transaction{
		ID:              transactionID,
		BuyerID:         claims.UserID,
		BuyerUsername:   claims.Username,
		SellerIDs:       sellerIDs,
		ShippingAddress: input.ShippingAddress,
		Notes:           input.Notes,
		TotalAmount:     totalAmount,
		Status:          common.StatusPending,
		CreatedAt:       now,
		UpdatedAt:       now,
		Items:           items,
	}

	if err := common.CreateTransaction(r.Context(), newTransaction); err != nil {
		restoreStock(r.Context(), reservations)

		common.WriteError(w, http.StatusInternalServerError, "failed to create transaction")
		return
	}

	if err := common.CreateTransactionItems(r.Context(), items); err != nil {

		if deleteErr := common.DeleteTransaction(r.Context(), transactionID); deleteErr != nil {
			log.Printf("could not roll back transaction %s: %v", transactionID, deleteErr)
		}

		restoreStock(r.Context(), reservations)

		common.WriteError(w, http.StatusInternalServerError, "failed to create transaction items")
		return
	}

	common.WriteJSON(w, http.StatusCreated, newTransaction)
}

func reserveStock(
	ctx context.Context,
	requests []checkoutItemRequest,
) (reservations []reservation, conflictMessage string, err error) {
	reservations = make([]reservation, 0, len(requests))

	for _, request := range requests {
		reserved, message, err := reserveOne(ctx, request)
		if err != nil {
			restoreStock(ctx, reservations)
			return nil, "", err
		}

		if message != "" {
			restoreStock(ctx, reservations)
			return nil, message, nil
		}

		reservations = append(reservations, reserved)
	}

	return reservations, "", nil
}

func reserveOne(
	ctx context.Context,
	request checkoutItemRequest,
) (reservation, string, error) {

	found, exists, err := common.ReadProduct(ctx, request.ProductID)
	if err != nil {
		return reservation{}, "", err
	}

	if !exists {
		return reservation{}, "a product in your cart is no longer available", nil
	}

	for attempt := range stockReservationRetries {
		current, etag, exists, err := common.ReadProductForUpdate(ctx, found.Category, found.ID)
		if err != nil {
			return reservation{}, "", err
		}

		if !exists {
			return reservation{}, fmt.Sprintf("%s is no longer available", found.Name), nil
		}

		if current.Stock < request.Quantity {
			return reservation{}, fmt.Sprintf("%s only has %d left in stock", current.Name, current.Stock), nil
		}

		current.Stock -= request.Quantity
		current.UpdatedAt = time.Now().UTC()

		changed, err := common.ReplaceProductIfUnchanged(ctx, current, etag)
		if err != nil {
			return reservation{}, "", err
		}

		if changed {
			return reservation{product: current, quantity: request.Quantity}, "", nil
		}

		log.Printf("stock for %s changed during checkout, retry %d", found.ID, attempt+1)
	}

	return reservation{}, fmt.Sprintf("%s is being ordered by someone else, please try again", found.Name), nil
}

func restoreStock(ctx context.Context, reservations []reservation) {
	for _, reserved := range reservations {
		restored := false

		for range stockReservationRetries {
			current, etag, exists, err := common.ReadProductForUpdate(ctx, reserved.product.Category, reserved.product.ID)
			if err != nil || !exists {
				break
			}

			current.Stock += reserved.quantity
			current.UpdatedAt = time.Now().UTC()

			changed, err := common.ReplaceProductIfUnchanged(ctx, current, etag)
			if err != nil {
				break
			}

			if changed {
				restored = true
				break
			}
		}

		if !restored {
			log.Printf("could not restore %d stock for product %s", reserved.quantity, reserved.product.ID)
		}
	}
}

func validateCheckout(request checkoutRequest) string {
	addressLength := utf8.RuneCountInString(request.ShippingAddress)

	switch {
	case addressLength < 10:
		return "shipping address must contain at least 10 characters"

	case addressLength > 500:
		return "shipping address cannot exceed 500 characters"

	case utf8.RuneCountInString(request.Notes) > 500:
		return "notes cannot exceed 500 characters"

	case len(request.Items) == 0:
		return "your cart is empty"

	case len(request.Items) > maxItemsPerOrder:
		return fmt.Sprintf("an order cannot contain more than %d different products", maxItemsPerOrder)
	}

	seen := make(map[string]struct{}, len(request.Items))

	for _, item := range request.Items {
		if strings.TrimSpace(item.ProductID) == "" {
			return "every cart item needs a productId"
		}

		if _, duplicate := seen[item.ProductID]; duplicate {
			return "the same product cannot appear twice in one order"
		}

		seen[item.ProductID] = struct{}{}

		if item.Quantity < 1 {
			return "quantity must be at least 1"
		}

		if item.Quantity > maxQuantityPerItem {
			return fmt.Sprintf("quantity cannot exceed %d per product", maxQuantityPerItem)
		}
	}

	return ""
}
