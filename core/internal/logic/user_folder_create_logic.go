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

type UserFolderCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserFolderCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserFolderCreateLogic {
	return &UserFolderCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserFolderCreateLogic) UserFolderCreate(req *types.UserFolderCreateRequest, userIdentity string) (resp *types.UserFolderCreateReply, err error) {
	var count int64
	l.svcCtx.DB.Model(&models.UserRepository{}).Where("user_identity = ? and parent_id=? and name=?", userIdentity, req.ParentId, req.Name).Count(&count)
	if count > 0 {
		return nil, errors.New("文件夹已存在")
	}
	identity := helper.GenerateUUid()
	ur := &models.UserRepository{
		Name:         req.Name,
		Identity:     identity,
		ParentID:     req.ParentId,
		UserIdentity: userIdentity,
	}
	err = l.svcCtx.DB.Create(ur).Error
	if err != nil {
		return nil, err
	}
	resp = &types.UserFolderCreateReply{Identity: identity}
	return

}
