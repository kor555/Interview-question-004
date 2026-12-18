package domain

import "gorm.io/gorm"

type UserProfile struct {
	gorm.Model
	UserID   uint   `json:"user_id"`
	Filename string `json:"filename"`
	Filetype string `json:"filetype"`
	Filesize int64  `json:"size"`
	Filedata string `json:"filedata"`
}
