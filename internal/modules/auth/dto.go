package auth

type SessionRequest struct {
	IDToken string `json:"id_token" validate:"required"`
}

type SessionResponse struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
