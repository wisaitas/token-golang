package response

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	StatusCode   int    `json:"status_code"`
}

type DPoPLoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	StatusCode   int    `json:"status_code"`
}

type RegisterResponse struct {
	StatusCode int `json:"status_code"`
}
