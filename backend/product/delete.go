package product

import (
	"net/http"

	"wcommerce/common"
)

func Delete(w http.ResponseWriter, r *http.Request) {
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
		common.WriteError(w, http.StatusForbidden, "you can only delete your own products")
		return
	}

	if err := common.DeleteProduct(r.Context(), existing.Category, existing.ID); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	_ = common.DeleteImage(r.Context(), existing.ImageURL)

	w.WriteHeader(http.StatusNoContent)
}
