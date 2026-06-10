package models

import (
	"gorm.io/gorm"
	"time"
)

type RepositoryPool struct {
	Id        int64          `gorm:"column:id;primaryKey;comment:自增id"`
	Identity  string         `gorm:"column:identity;type:varchar(255);not null;comment:身份"`
	Hash      string         `gorm:"column:hash;type:varchar(32);comment:文件的唯一标识"`
	Name      string         `gorm:"column:name;type:varchar(255);not null;comment:昵称"`
	Ext       string         `gorm:"column:ext;type:char(18);not null;comment:文件扩展名"`
	Size      int64          `gorm:"column:size;type:int;not null;comment:文件大小"`
	Path      string         `gorm:"column:path;type:varchar(255);not null;comment:文件路径"`
	CreatedAt time.Time      `gorm:"column:created_at;index;type:datetime;not null;comment:创建时间"`
	UpdatedAt time.Time      `gorm:"column:updated_at;index;type:datetime;comment:更新时间"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:datetime;comment:删除时间"`
}

func (u *RepositoryPool) TableName() string { return "repository_pool" }
