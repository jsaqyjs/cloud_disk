package test

import (
	models2 "cloud_disk/core/models"
	"encoding/json"
	"fmt"
	"testing"
)

func TestGorm(t *testing.T) {

	db := models2.Init("root:root@tcp(127.0.0.1:3306)/cloud_disk?charset=utf8mb4&parseTime=True&loc=Local")
	user := models2.UserBasic{}
	db.Where("id = ?", 1).First(&user)
	jsonData, err := json.MarshalIndent(user, "", " ")
	if err != nil {
		fmt.Println("JSON 序列化失败:", err)
		return
	}

	fmt.Println(string(jsonData))

}
