package models

import (
	"gorm.io/gorm"
	"time"
)

type ShareBasic struct {
	Id                     int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Identity               string         `gorm:"column:identity;type:varchar(255);not null;comment:身份"`
	UserIdentity           string         `gorm:"column:user_identity;type:varchar(255);comment:用户身份"`
	UserRepositoryIdentity string         `gorm:"column:user_repository_identity;type:varchar(36);comment:用户仓库身份"`
	RepositoryIdentity     string         `gorm:"column:repository_identity;type:varchar(255);comment:仓库身份"`
	ClickNum               int64          `gorm:"column:click_num;type:int(15);comment:点击次数"`
	ExpiredTime            int64          `gorm:"column:expired_time;type:int(11);comment:分享失效时间 单位s 0为永不失效"`
	CreatedAt              time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	UpdatedAt              time.Time      `gorm:"column:updated_at;index;type:datetime;comment:更新时间"`
	DeletedAt              gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
}

func (u *ShareBasic) TableName() string { return "share_basic" }
