package auth

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	CSRFToken string
}

func ToLoginResult(csrfToken string) *LoginResult {
	return &LoginResult{CSRFToken: csrfToken}
}
