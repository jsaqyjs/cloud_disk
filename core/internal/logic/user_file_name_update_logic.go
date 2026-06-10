// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/models"
	"context"
	"errors"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserFileNameUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserFileNameUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserFileNameUpdateLogic {
	return &UserFileNameUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserFileNameUpdateLogic) UserFileNameUpdate(req *types.UserFileNameUpdateRequest, userIdentity string) (resp *types.UserFileNameUpdateReply, err error) {
	var count int64
	l.svcCtx.DB.Model(&models.UserRepository{}).Where("name=? and parent_id= (select parent_id from user_repository ur where ur.identity=?)",
		req.Name, req.Identity).Count(&count)
	if count > 0 {
		return nil, errors.New("文件已存在")
	}

	data := &models.UserRepository{Name: req.Name}
	err = l.svcCtx.DB.Where("identity=? and  user_identity=?", req.Identity, userIdentity).Updates(data).Error
	if err != nil {
		return nil, err
	}

	return
}
