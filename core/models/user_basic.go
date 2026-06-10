package models

import (
	"gorm.io/gorm"
	"time"
)

type UserBasic struct {
	Id        int64          `gorm:"column:id;primaryKey;comment:自增id" json:"id" `
	Identity  string         `gorm:"column:identity;type:varchar(255);not null;comment:身份" json:"identity"`
	Email     string         `gorm:"column:email;type:char(30);comment:邮箱" json:"email"`
	Name      string         `gorm:"column:name;type:varchar(20);not null;comment:昵称"  json:"name"`
	Password  string         `gorm:"column:password;type:varchar(255);not null;comment:密码" json:"password"`
	CreatedAt time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;index;type:datetime;comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间" json:"deleted_at"`
}

func (u *UserBasic) TableName() string { return "user_basic" }
