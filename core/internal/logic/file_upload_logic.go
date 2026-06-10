// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"context"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FileUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadLogic {
	return &FileUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FileUploadLogic) FileUpload(req *types.FileUploadRequest) (resp *types.FileUploadReply, err error) {
	// todo: add your logic here and delete this line
	fr := &models.RepositoryPool{
		Identity: helper.GenerateUUid(),
		Name:     req.Name,
		Ext:      req.Ext,
		Hash:     req.Hash,
		Path:     req.Path,
		Size:     req.Size,
	}
	tx := l.svcCtx.DB.Create(fr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &types.FileUploadReply{Identity: fr.Identity, Ext: req.Ext, Name: req.Name}, nil
}
