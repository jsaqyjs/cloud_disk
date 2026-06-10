package define

import "github.com/golang-jwt/jwt/v4"

type UserClaim struct {
	Id       int64  `json:"id"`
	Identity string `json:"identity"`
	Name     string `json:"name"`
	jwt.RegisteredClaims
}

var MyJwtKey = "cloud-disk"
var Ak = "HPUAZSNJRO4TX1A0K1CG"
var Sk = "zxtZXUDqGFqBYssUFpeq3tHyPoNwJIWUcH5WOkKf"
var Endpoint = "https://obs.cn-east-3.myhuaweicloud.com/"
var Bucket = "cloud-disk"

// 分页参数
var PageSize = 10
