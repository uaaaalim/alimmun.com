package auth

import "time"

type RevocationReason string

const (
	RevocationManual   RevocationReason = "manual"
	RevocationSecurity RevocationReason = "security"
	RevocationExpired  RevocationReason = "expired"
	RevocationLimit    RevocationReason = "limit"
)

type User struct {
	ID           string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Username     string `gorm:"type:varchar(32)"`
	Email        string
	PasswordHash string `json:"-"`
	CreatedAt    time.Time
	UpdatedAt    time.Time

	Profile  *Profile  `gorm:"foreignKey:UserID;references:ID"`
	Sessions []Session `gorm:"foreignKey:UserID;references:ID"`
}

type Session struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string `gorm:"type:uuid"`
	TokenHash        string
	UserAgent        string
	IPAddress        string `gorm:"type:inet"`
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	RevocationReason *RevocationReason `gorm:"type:session_revocation_reason"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Profile struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string  `gorm:"type:uuid"`
	DisplayName string  `json:"display_name"`
	AvatarURL   *string `json:"avatar_url"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
