package transaction

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"wcommerce/common"
)

type updateStatusRequest struct {
	Status string `json:"status"`
}

func UpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims, ok := common.RequireAuth(r)
	if !ok {
		common.WriteError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	if claims.Role != common.RoleAdmin {
		common.WriteError(w, http.StatusForbidden, "only a seller can update an order's status")
		return
	}

	var input updateStatusRequest

	if err := common.ReadJSON(w, r, &input); err != nil {
		common.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.Status = strings.ToLower(common.CleanText(input.Status))

	if !common.IsKnownStatus(input.Status) {
		common.WriteError(w, http.StatusBadRequest, "status must be one of: "+strings.Join(common.Statuses, ", "))
		return
	}

	transactionID := common.CleanText(r.PathValue("id"))

	existing, exists, err := common.ReadTransaction(r.Context(), transactionID)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to read transaction")
		return
	}

	if !exists {
		common.WriteError(w, http.StatusNotFound, "transaction not found")
		return
	}

	if !slices.Contains(existing.SellerIDs, claims.UserID) {
		common.WriteError(w, http.StatusForbidden, "this order does not contain any of your products")
		return
	}

	if !common.CanTransition(existing.Status, input.Status) {
		common.WriteError(w, http.StatusConflict, fmt.Sprintf(
			"an order with status %q cannot be moved to %q",
			existing.Status,
			input.Status,
		))
		return
	}

	updated := existing
	updated.Status = input.Status
	updated.UpdatedAt = time.Now().UTC()

	if err := common.ReplaceTransaction(r.Context(), updated); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to update transaction status")
		return
	}

	if input.Status == common.StatusCancelled {
		restoreStock(r.Context(), reservationsFromItems(existing.Items))
	}

	common.WriteJSON(w, http.StatusOK, updated)
}

func reservationsFromItems(items []common.Item) []reservation {
	reservations := make([]reservation, 0, len(items))

	for _, item := range items {
		reservations = append(reservations, reservation{
			product: common.Product{
				ID:       item.ProductID,
				Category: item.ProductCategory,
				Name:     item.ProductName,
			},
			quantity: item.Quantity,
		})
	}

	return reservations
}
