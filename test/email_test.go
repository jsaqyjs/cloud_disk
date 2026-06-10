package test

import (
	"crypto/tls"
	"github.com/jordan-wright/email"
	"net/smtp"
	"testing"
)

func TestEmail(t *testing.T) {
	e := email.NewEmail()
	e.From = "Get <3075500852@qq.com>"
	e.To = []string{"19831958183@163.com"}
	e.Subject = "验证码发送测试"
	e.HTML = []byte("您的验证码是: <b>123456</b>")
	err := e.SendWithTLS("smtp.qq.com:465", smtp.PlainAuth("", "3075500852@qq.com", "xvssusnqelagdfcg", "smtp.qq.com"), &tls.Config{InsecureSkipVerify: true, ServerName: "smtp.qq.com"})
	if err != nil {
		t.Fatal(err)
		return
	}

}
