// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package middleware

import (
	"cloud_disk/core/helper"
	"fmt"
	"net/http"
)

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized"))
			return
		}
		uc, err := helper.AnalyzeToken(authHeader)
		if uc == nil {
			fmt.Println("uc 是 nil")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("解析用户信息失败"))
			return
		}
		fmt.Println("uc的身份认证" + uc.Identity)
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(err.Error() + "这里的问题"))
			return
		}

		r.Header.Set("UserId", fmt.Sprintf("%d", uc.ID))
		r.Header.Set("UserIdentity", uc.Identity)
		r.Header.Set("UserName", uc.Name)
		next(w, r)
	}
}
