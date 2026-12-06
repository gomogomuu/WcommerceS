package transaction

import (
	"net/http"

	"wcommerce/common"
)

type listResponse struct {
	Transactions []common.Transaction `json:"transactions"`
	Total        int                  `json:"total"`
}

func List(w http.ResponseWriter, r *http.Request) {
	claims, ok := common.RequireAuth(r)
	if !ok {
		common.WriteError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	var (
		transactions []common.Transaction
		err          error
	)

	if claims.Role == common.RoleAdmin {
		transactions, err = common.QueryTransactionsForSeller(r.Context(), claims.UserID)
	} else {
		transactions, err = common.QueryTransactionsForBuyer(r.Context(), claims.UserID)
	}

	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to list transactions")
		return
	}

	common.WriteJSON(w, http.StatusOK, listResponse{
		Transactions: transactions,
		Total:        len(transactions),
	})
}
