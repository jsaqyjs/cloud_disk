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

type ShareBasicCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShareBasicCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShareBasicCreateLogic {
	return &ShareBasicCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShareBasicCreateLogic) ShareBasicCreate(req *types.ShareBasicCreateRequest, userIdentity string) (resp *types.ShareBasicCreateReply, err error) {
	ur := &models.UserRepository{}
	err = l.svcCtx.DB.Where("identity=?", req.UserRepositoryIdentity).First(ur).Error
	if err != nil {
		return nil, errors.New("未分享成功")
	}

	identity := helper.GenerateUUid()
	data := &models.ShareBasic{
		UserIdentity:           userIdentity,
		RepositoryIdentity:     ur.RepositoryIdentity,
		UserRepositoryIdentity: req.UserRepositoryIdentity,
		Identity:               identity,
		ClickNum:               0,
		ExpiredTime:            req.ExpiredTime,
	}
	err = l.svcCtx.DB.Create(data).Error
	if err != nil {
		return nil, err
	}
	resp = &types.ShareBasicCreateReply{Identity: identity}
	return
}
