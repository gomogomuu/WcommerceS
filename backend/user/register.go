package user

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"wcommerce/common"
)

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userResponse struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type authenticationResponse struct {
	AccessToken string       `json:"accessToken"`
	TokenType   string       `json:"tokenType"`
	ExpiresIn   int64        `json:"expiresIn"`
	User        userResponse `json:"user"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var input registerRequest

	if err := common.ReadJSON(w, r, &input); err != nil {
		common.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.Username = common.NormalizeUsername(input.Username)

	if message := common.ValidateCredentials(input.Username, input.Password); message != "" {
		common.WriteError(w, http.StatusBadRequest, message)
		return
	}

	_, found, err := common.ReadUserByUsername(r.Context(), input.Username)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to check username")
		return
	}

	if found {
		common.WriteError(w, http.StatusConflict, "username already exists")
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	newUser := common.User{
		ID:           uuid.NewString(),
		Username:     input.Username,
		PasswordHash: string(passwordHash),
		Role:         common.RoleBuyer,
		CreatedAt:    time.Now().UTC(),
	}

	if err := common.CreateUser(r.Context(), newUser); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	response, err := buildAuthenticationResponse(newUser)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "failed to generate access token")
		return
	}

	common.WriteJSON(w, http.StatusCreated, response)
}

func buildAuthenticationResponse(user common.User) (authenticationResponse, error) {
	accessToken, err := common.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		return authenticationResponse{}, err
	}

	return authenticationResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(common.AccessTokenTTL().Seconds()),
		User: userResponse{
			UserID:   user.ID,
			Username: user.Username,
			Role:     user.Role,
		},
	}, nil
}
