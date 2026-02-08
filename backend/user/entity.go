package user

import "time"

type User struct {
	ID             int       `gorm:"primaryKey"`
	Name           string    `json:"name"`
	Occupation     string    `json:"occupation"`
	Email          string    `gorm:"unique" json:"email"`
	PasswordHash   string    `json:"-"`
	Role           string    `json:"role"`
	AvatarFileName string    `json:"avatar_file_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
