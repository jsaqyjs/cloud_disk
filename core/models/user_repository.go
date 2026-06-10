package models

import (
	"gorm.io/gorm"
	"time"
)

type UserRepository struct {
	Id                 int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Identity           string         `gorm:"column:identity;type:varchar(255);not null;comment:身份"`
	UserIdentity       string         `gorm:"column:user_identity;type:varchar(255);comment:用户身份"`
	ParentID           int64          `gorm:"column:parent_id;type:int(11);comment:关联id"`
	RepositoryIdentity string         `gorm:"column:repository_identity;type:varchar(255);comment:仓库身份"`
	Name               string         `gorm:"column:name;type:varchar(20);not null;comment:昵称"`
	Ext                string         `gorm:"column:ext;type:char(18);not null;comment:文件扩展名"`
	CreatedAt          time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;index;type:datetime;comment:更新时间"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
}

func (u *UserRepository) TableName() string { return "user_repository" }
