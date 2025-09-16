package domain

// Token types
const (
	TokenTypeBearer = "Bearer"
)

// Token expiration times (in seconds)
const (
	AccessTokenExpiration  = 3600  // 1 hour
	RefreshTokenExpiration = 86400 // 24 hours
)

// User roles
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// Validation messages
const (
	ValidationRequired  = "This field is required"
	ValidationEmail     = "Invalid email format"
	ValidationMinLength = "Minimum length is %d characters"
	ValidationMaxLength = "Maximum length is %d characters"
	ValidationPassword  = "Password must be at least 6 characters long"
)
