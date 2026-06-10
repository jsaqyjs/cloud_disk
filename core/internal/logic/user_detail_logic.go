// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/models"
	"context"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDetailLogic {
	return &UserDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserDetailLogic) UserDetail(req *types.DetailRequest) (resp *types.DetailReply, err error) {
	// todo: add your logic here and delete this line
	user := models.UserBasic{}
	// 1.从数据库中查询当前用户
	err = l.svcCtx.DB.Where("identity=?", req.Identity).Find(&user).Error
	if err != nil {
		return nil, err
	}
	resp = new(types.DetailReply)
	resp.Name = user.Name
	resp.Email = user.Email

	return
}
