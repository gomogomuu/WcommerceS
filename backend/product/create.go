package product

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"wcommerce/common"
)

func Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := common.RequireAuth(r)
	if !ok {
		common.WriteError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	if claims.Role != common.RoleAdmin {
		common.WriteError(w, http.StatusForbidden, "only a seller can create products")
		return
	}

	input, imageURL, message := parseWriteForm(w, r, "")
	if message != "" {
		common.WriteError(w, http.StatusBadRequest, message)
		return
	}

	now := time.Now().UTC()

	newProduct := common.Product{
		ID:             uuid.NewString(),
		Category:       input.Category,
		Name:           input.Name,
		Description:    input.Description,
		Price:          input.Price,
		Stock:          input.Stock,
		ImageURL:       imageURL,
		SellerID:       claims.UserID,
		SellerUsername: claims.Username,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := common.CreateProduct(r.Context(), newProduct); err != nil {

		_ = common.DeleteImage(r.Context(), imageURL)

		common.WriteError(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	common.WriteJSON(w, http.StatusCreated, newProduct)
}
