// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"
	"cloud_disk/core/models"
	"context"
	"github.com/zeromicro/go-zero/core/logx"
)

type UserRepositorySaveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserRepositorySaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserRepositorySaveLogic {
	return &UserRepositorySaveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserRepositorySaveLogic) UserRepositorySave(req *types.UserRepositorySaveRequest, userIdentity string) (resp *types.UserRepositorySaveReply, err error) {
	// todo: add your logic here and delete this line

	ur := &models.UserRepository{
		RepositoryIdentity: req.RepositoryIdentity,
		Name:               req.Name,
		Identity:           helper.GenerateUUid(),
		UserIdentity:       userIdentity,
		ParentID:           req.ParentID,
		Ext:                req.Ext,
	}
	err = l.svcCtx.DB.Create(ur).Error
	if err != nil {
		return nil, err
	}
	return &types.UserRepositorySaveReply{}, nil
}
