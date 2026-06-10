// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"cloud_disk/core/models"
	"context"
	"gorm.io/gorm"

	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ShareBasicDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShareBasicDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShareBasicDetailLogic {
	return &ShareBasicDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShareBasicDetailLogic) ShareBasicDetail(req *types.ShareBasicDetailRequest) (resp *types.ShareBasicDetailReply, err error) {
	//对点击次数进行更新

	err = l.svcCtx.DB.Model(&models.ShareBasic{}).
		Where("identity = ?", req.Identity).
		Update("click_num", gorm.Expr("click_num + 1")).Error
	if err != nil {
		return nil, err
	}
	//Name               string `json:"name"`
	//Size               int    `json:"size"`
	//Ext                string `json:"ext"`
	//Path               string `json:"path"`
	//RepositoryIdentity string `json:"repository_identity,optional"` // 可选
	resp = &types.ShareBasicDetailReply{}
	err = l.svcCtx.DB.Table("share_basic").
		Select("share_basic.repository_identity,user_repository.name,repository_pool.size,repository_pool.ext,"+
			"repository_pool.path").
		Joins("LEFT Join repository_pool ON repository_pool.identity=share_basic.repository_identity").
		Joins("LEFT Join user_repository ON user_repository.identity=share_basic.user_repository_identity").
		Where("share_basic.identity=?", req.Identity).Scan(resp).Error
	if err != nil {
		return nil, err
	}
	return
}
