// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/models"
	"context"
	"errors"
	"gorm.io/gorm"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserFileMoveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserFileMoveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserFileMoveLogic {
	return &UserFileMoveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserFileMoveLogic) UserFileMove(req *types.UserFileMoveRequest, userIdentity string) (resp *types.UserFileMoveReply, err error) {
	ur := &models.UserRepository{}
	err = l.svcCtx.DB.Where("user_identity = ? and identity=?", userIdentity, req.ParentIdentity).First(ur).Error
	if err == gorm.ErrRecordNotFound {
		return nil, errors.New("文件夹不存在")
	}
	if err != nil {
		return
	}
	err = l.svcCtx.DB.Where("identity=?", req.Identity).Updates(&models.UserRepository{ParentID: ur.Id}).Error
	if err != nil {
		return
	}
	return

}
