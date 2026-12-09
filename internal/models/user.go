package models

type User struct {
	RiderID      string `json:"riderid"`
	UserName     string `json:"username"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
}

type SignUpRequest struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmpassword"`
}

type SigninRequest struct {
	Email    string `json:"email,omitempty"`
	UserName string `json:"username,omitempty"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken string `json:"access_token"`
	User        User   `json:"user"`
}
