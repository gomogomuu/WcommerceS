package product

import (
	"net/http"
	"time"

	"wcommerce/common"
)

func Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := common.RequireAuth(r)
	if !ok {
		common.WriteError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	productID := common.CleanText(r.PathValue("id"))

	existing, exists, err := common.ReadProduct(r.Context(), productID)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to read product")
		return
	}

	if !exists {
		common.WriteError(w, http.StatusNotFound, "product not found")
		return
	}

	if existing.SellerID != claims.UserID {
		common.WriteError(w, http.StatusForbidden, "you can only edit your own products")
		return
	}

	input, imageURL, message := parseWriteForm(w, r, existing.ImageURL)
	if message != "" {
		common.WriteError(w, http.StatusBadRequest, message)
		return
	}

	updated := existing
	updated.Name = input.Name
	updated.Description = input.Description
	updated.Category = input.Category
	updated.Price = input.Price
	updated.Stock = input.Stock
	updated.ImageURL = imageURL
	updated.UpdatedAt = time.Now().UTC()

	if existing.Category != updated.Category {
		if err := common.CreateProduct(r.Context(), updated); err != nil {
			common.WriteError(w, http.StatusInternalServerError, "failed to move product to the new category")
			return
		}

		if err := common.DeleteProduct(r.Context(), existing.Category, existing.ID); err != nil {
			common.WriteError(w, http.StatusInternalServerError, "failed to remove the product from its old category")
			return
		}
	} else if err := common.ReplaceProduct(r.Context(), updated); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to update product")
		return
	}

	if existing.ImageURL != "" && existing.ImageURL != updated.ImageURL {
		_ = common.DeleteImage(r.Context(), existing.ImageURL)
	}

	common.WriteJSON(w, http.StatusOK, updated)
}
