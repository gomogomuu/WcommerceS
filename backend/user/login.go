package user

import (
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"wcommerce/common"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest

	if err := common.ReadJSON(w, r, &input); err != nil {
		common.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.Username = common.NormalizeUsername(input.Username)

	if input.Username == "" || input.Password == "" {
		common.WriteError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	found, exists, err := common.ReadUserByUsername(r.Context(), input.Username)

	invalidCredentials := func() {
		common.WriteError(w, http.StatusUnauthorized, "invalid username or password")
	}

	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to check username")
		return
	}

	if !exists {
		invalidCredentials()
		return
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(found.PasswordHash),
		[]byte(input.Password),
	); err != nil {
		invalidCredentials()
		return
	}

	response, err := buildAuthenticationResponse(found)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to generate access token")
		return
	}

	common.WriteJSON(w, http.StatusOK, response)
}
