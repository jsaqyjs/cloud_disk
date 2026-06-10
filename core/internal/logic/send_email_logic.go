// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"context"
	"errors"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendEmailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSendEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendEmailLogic {
	return &SendEmailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendEmailLogic) SendEmail(req *types.SendCodeRequest) (resp *types.SendCodeReply, err error) {
	// todo: add your logic here and delete this line
	user := new(models.UserBasic)
	err = l.svcCtx.DB.Where("email=?", req.Email).First(&user).Error
	if err == nil {
		err = errors.New("该邮箱已经被注册")
		return nil, err
	}
	code, err := helper.SendEmail(req.Email)
	if err != nil {
		return nil, err
	}
	// 把code存储到redis中
	_, err = helper.SaveEmailCode(l.svcCtx.RDB, l.ctx, req.Email, code)
	if err != nil {
		return nil, err
	}
	resp = new(types.SendCodeReply)
	resp.Message = "邮箱验证码发送成功"
	return
}
