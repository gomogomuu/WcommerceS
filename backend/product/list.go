package product

import (
	"net/http"

	"wcommerce/common"
)

type listResponse struct {
	Products   []common.Product `json:"products"`
	Categories []string         `json:"categories"`
	Total      int              `json:"total"`
}

func List(w http.ResponseWriter, r *http.Request) {
	search := common.CleanText(r.URL.Query().Get("q"))
	category := common.CleanText(r.URL.Query().Get("category"))
	sort := common.CleanText(r.URL.Query().Get("sort"))

	if category != "" && !common.IsKnownCategory(category) {
		common.WriteError(w, http.StatusBadRequest, "unknown category")
		return
	}

	sellerID := ""

	if r.URL.Query().Get("mine") == "true" {
		claims := common.OptionalAuth(r)
		if claims == nil || claims.Role != common.RoleAdmin {
			common.WriteError(w, http.StatusForbidden, "only a seller can list their own products")
			return
		}

		sellerID = claims.UserID
	}

	products, err := common.QueryProducts(r.Context(), search, category, sellerID, sort)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	common.WriteJSON(w, http.StatusOK, listResponse{
		Products:   products,
		Categories: common.Categories,
		Total:      len(products),
	})
}
