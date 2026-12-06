package product

import (
	"net/http"

	"wcommerce/common"
)

func Get(w http.ResponseWriter, r *http.Request) {
	productID := common.CleanText(r.PathValue("id"))

	found, exists, err := common.ReadProduct(r.Context(), productID)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to read product")
		return
	}

	if !exists {
		common.WriteError(w, http.StatusNotFound, "product not found")
		return
	}

	common.WriteJSON(w, http.StatusOK, found)
}
