package response

import "github.com/Zyprush18/Scorely/helper"

type Users struct {
	IdUser   uint   `json:"id_user" `
	Email    string `json:"email"`
	RoleId   uint   `json:"role_id"`
	RoleName string `json:"role_name"`
	RoleCode string `json:"role_code"`
	Model helper.Models `gorm:"embedded"`
}