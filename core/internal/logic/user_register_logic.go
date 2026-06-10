// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"context"
	"errors"
	"fmt"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserRegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserRegisterLogic {
	return &UserRegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserRegisterLogic) UserRegister(req *types.RegisterRequest) (resp *types.RegisterReply, err error) {
	// todo: add your logic here and delete this line
	code, err := l.svcCtx.RDB.Get(l.ctx, req.Email).Result()
	fmt.Println(code, req.Code)

	if err != nil {
		err = errors.New("已过期的验证码")
		return nil, err
	}
	if code != req.Code {
		err = errors.New("验证码错误")
		return nil, err
	}
	var cnt int64
	err = l.svcCtx.DB.Model(&models.UserBasic{}).Where("name = ?", req.Name).Count(&cnt).Error
	if err != nil {
		return nil, err
	}
	if cnt > 0 {
		err = errors.New("用户名已存在")
		return nil, err
	}
	user := models.UserBasic{
		Name:     req.Name,
		Identity: helper.GenerateUUid(),
		Email:    req.Email,
		Password: helper.GetMd5(req.Password),
	}
	l.svcCtx.DB.Create(&user)
	resp = &types.RegisterReply{
		Message: "success",
	}
	return
}
