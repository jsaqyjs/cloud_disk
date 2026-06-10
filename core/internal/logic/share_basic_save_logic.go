// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"context"
	"errors"
	"gorm.io/gorm"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ShareBasicSaveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShareBasicSaveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShareBasicSaveLogic {
	return &ShareBasicSaveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShareBasicSaveLogic) ShareBasicSave(req *types.ShareBasicSaveRequest, userIdentity string) (resp *types.ShareBasicSaveReply, err error) {
	rp := &models.UserRepository{}
	err = l.svcCtx.DB.Where("identity=?", req.UserRepositoryIdentity).First(rp).Error
	if err == gorm.ErrRecordNotFound {
		return nil, errors.New("repository not found")
	}
	if err != nil {
		return nil, err
	}
	ur := &models.UserRepository{
		UserIdentity:       userIdentity,
		ParentID:           req.ParentId,
		RepositoryIdentity: rp.RepositoryIdentity,
		Identity:           helper.GenerateUUid(),
		Ext:                rp.Ext,
		Name:               rp.Name,
	}
	err = l.svcCtx.DB.Create(ur).Error
	if err != nil {
		return nil, err
	}
	resp = &types.ShareBasicSaveReply{Identity: ur.Identity}
	return resp, nil

}
