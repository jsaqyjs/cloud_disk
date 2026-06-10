package helper

import (
	"cloud_disk/core/define"
	"context"
	"crypto/md5"
	"crypto/tls"
	"errors"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/golang-jwt/jwt/v4"
	"github.com/huaweicloud/huaweicloud-sdk-go-obs/obs"
	"github.com/jordan-wright/email"
	uuid "github.com/satori/go.uuid"
	"math/rand"
	"net/http"
	"net/smtp"
	"os"
	"path"
	"strconv"
	"time"
)

// 生成md5
func GetMd5(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

// 生成Token
func GenerateToken(id int64, identity string, name string) (string, error) {
	// id
	// identity
	// name
	claims := &define.UserClaim{
		Identity: identity,
		Id:       id,
		Name:     name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),

			// 签发时间（可选但推荐）
			IssuedAt: jwt.NewNumericDate(time.Now()),

			// 签发者（可选）
			Issuer: "meeting-user",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(define.MyJwtKey))
	if err != nil {
		return "", err
	}
	return tokenString, nil

}

// 解析Token
func AnalyzeToken(tokenString string) (*define.UserClaim, error) {
	uc := new(define.UserClaim)
	claims, err := jwt.ParseWithClaims(tokenString, uc, func(token *jwt.Token) (interface{}, error) {
		return []byte(define.MyJwtKey), nil
	})
	if err != nil {
		return nil, err
	}
	if !claims.Valid {
		return nil, errors.New("invalid token")
	}
	return uc, nil
}

// 发送验证码
func SendEmail(emails string) (string, error) {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	s := ""
	for i := 0; i < 5; i++ {
		s += strconv.Itoa(rand.Intn(10))
	}
	e := email.NewEmail()
	e.From = "Get <3075500852@qq.com>"
	e.To = []string{emails}
	e.Subject = "验证码发送测试"
	e.HTML = []byte("您的验证码是: <b>" + s + "</b>")
	err := e.SendWithTLS("smtp.qq.com:465", smtp.PlainAuth("", "3075500852@qq.com", "xvssusnqelagdfcg", "smtp.qq.com"), &tls.Config{InsecureSkipVerify: true, ServerName: "smtp.qq.com"})
	if err != nil {
		return "发送验证码成功验证码失败", err
	}
	return s, nil
}
func SaveEmailCode(RDB *redis.Client, ctx context.Context, email string, code string) (string, error) {
	err := RDB.Set(ctx, email, code, 5*time.Minute).Err()
	if err != nil {
		return "保存失败", err
	}
	return "保存成功", nil
}
func GenerateUUid() string {
	return uuid.NewV4().String()
}

// 文件上传到华为云
func CosUpload(r *http.Request) (string, error) {
	ak := os.Getenv(define.Ak)
	sk := os.Getenv(define.Sk)
	// 【可选】如果使用临时AK/SK和SecurityToken访问OBS，同样建议您尽量避免使用硬编码，以降低信息泄露风险。您可以通过环境变量获取访问密钥AK/SK，也可以使用其他外部引入方式传入。
	// securityToken := os.Getenv("SecurityToken")
	// endpoint填写Bucket对应的Endpoint, 这里以华北-北京四为例，其他地区请按实际情况填写。
	endPoint := define.Endpoint
	// 创建obsClient实例
	// 如果使用临时AKSK和SecurityToken访问OBS，需要在创建实例时通过obs.WithSecurityToken方法指定securityToken值。
	obsClient, err := obs.New(ak, sk, endPoint)
	if err != nil {
		fmt.Printf("Create obsClient error, errMsg: %s", err.Error())
		return "", err // 添加返回
	}
	input := &obs.PutObjectInput{}
	// 指定存储桶名称
	input.Bucket = define.Bucket
	// 指定上传对象，此处以 example/objectname 为例。
	file, fileHeade, err := r.FormFile("file")
	if err != nil {
		fmt.Printf("获取文件失败: %s", err.Error())
		return "", err
	}
	defer file.Close() // 重要：必须关闭文件流

	input.Key = "exam/" + GenerateUUid() + path.Ext(fileHeade.Filename)
	// 指定本地文件，此处以localfile为例
	input.Body = file
	// 文件上传
	output, err := obsClient.PutObject(input)
	if err == nil {
		fmt.Printf("Put object(%s) under the bucket(%s) successful!\n", input.Key, input.Bucket)
		fmt.Printf("StorageClass:%s, ETag:%s\n",
			output.StorageClass, output.ETag)
		re := "https://" + input.Bucket + ".obs.cn-east-3.myhuaweicloud.com/" + input.Key
		return re, err
	}
	fmt.Printf("Put object(%s) under the bucket(%s) fail!\n", input.Key, input.Bucket)
	if obsError, ok := err.(obs.ObsError); ok {
		fmt.Println("An ObsError was found, which means your request sent to OBS was rejected with an error response.")
		fmt.Println(obsError.Error())
	} else {
		fmt.Println("An Exception was found, which means the client encountered an internal problem when attempting to communicate with OBS, for example, the client was unable to access the network.")
		fmt.Println(err)
	}
	fmt.Println("An Exception was found:", err.Error())

	// https://cloud-disk.obs.cn-east-3.myhuaweicloud.com/exam/abc.png
	return "", err
}
