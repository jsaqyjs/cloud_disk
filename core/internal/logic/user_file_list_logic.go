// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/define"
	"context"
	"time"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserFileListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserFileListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserFileListLogic {
	return &UserFileListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UserFileListLogic) UserFileList(req *types.UserFileListRequest, userIdentity string) (resp *types.UserFileListReply, err error) {
	uf := make([]*types.UserFile, 0)
	size := req.Size
	if size == 0 {
		size = define.PageSize
	}
	page := req.Page
	if page == 0 {
		page = 1
	}
	offset := (page - 1) * size
	//type UserFile {
	//	Id                 int64  `json:"id"`
	//	Name               string `json:"name"`
	//	Size               int    `json:"size"`
	//	Ext                string `json:"ext"`
	//	Path               string `json:"path"`
	//	RepositoryIdentity string `json:"repositoryIdentity"`
	//	Identity           string `json:"identity"`
	//}
	err = l.svcCtx.DB.Table("user_repository").
		Joins("LEFT JOIN repository_pool ON user_repository.repository_identity = repository_pool.identity").
		Where("user_repository.parent_id = ? AND user_repository.user_identity = ? ", req.Id, userIdentity).
		Where("user_repository.deleted_at=? or  user_repository.deleted_at is null", time.Time{}.Format("2006-01-02 15:04:05")).
		Select("user_repository.id, user_repository.name, repository_pool.size, user_repository.ext, " +
			"repository_pool.path, repository_pool.identity").
		Limit(size).
		Offset(offset).
		Scan(&uf).Error // 必须用 Scan

	if err != nil {
		return nil, err
	}
	var cnt int64
	err = l.svcCtx.DB.Table("user_repository").Where("parent_id=? and user_identity = ?", req.Id, userIdentity).
		Where("user_repository.deleted_at=? or  user_repository.deleted_at is null", time.Time{}.Format("2006-01-02 15:04:05")).
		Count(&cnt).Error
	if err != nil {
		return nil, err
	}
	resp = new(types.UserFileListReply)
	resp.List = uf
	resp.Count = cnt
	return
}
