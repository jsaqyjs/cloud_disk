// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserLogic {
	return &UserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserLogic) User(req *types.LoginRequest) (resp *types.LoginReply, err error) {
	// todo: add your logic here and delete this line
	user := new(models.UserBasic)
	// 1.从数据库中查询当前用户
	err = l.svcCtx.DB.Where("name=? and password=?", req.Name, helper.GetMd5(req.Password)).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err // 数据库错误
	}

	// 2.生成token
	fmt.Println(user.Id, user.Identity, user.Name)
	token, err := helper.GenerateToken(user.Id, user.Identity, user.Name)
	if err != nil {
		return nil, err // 数据库错误
	}
	resp = new(types.LoginReply)
	resp.Token = token
	uc, err := helper.AnalyzeToken(token)
	fmt.Println(uc.ID, uc.Identity, uc.Name)
	return
}
