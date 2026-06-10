package models

import (
	"cloud_disk/core/internal/config"
	"fmt"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Init(Dsn string) *gorm.DB {
	//dsn := "root:root@tcp(127.0.0.1:3306)/cloud_disk?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(Dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Info)})
	if err != nil {
		fmt.Println("gorm init Error: ", err)
	}
	//err = db.AutoMigrate(&RepositoryPool{}, &UserRepository{}, &ShareBasic{}, &UserBasic{})
	//if err != nil {
	//	fmt.Println("gorm create database Error: ", err)
	//}
	return db
}
func InitRdb(c config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     c.Redis.Addr, // redis 修改地址
		Password: "",           // no password set
		DB:       0,            // use default DB
	})
}
