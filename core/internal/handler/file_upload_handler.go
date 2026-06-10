// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package handler

import (
	"cloud_disk/core/helper"
	"cloud_disk/core/models"
	"crypto/md5"
	"fmt"
	"net/http"
	"path"

	"cloud_disk/core/internal/logic"
	"cloud_disk/core/internal/svc"
	"cloud_disk/core/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func FileUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.FileUploadRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		file, fileHeader, err := r.FormFile("file")

		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		b := make([]byte, fileHeader.Size)
		file.Read(b)
		hash := fmt.Sprintf("%x", md5.Sum(b))
		rq := new(models.RepositoryPool)
		svcCtx.DB.Where("hash = ?", hash).First(&rq)
		if len(rq.Hash) > 0 {
			httpx.OkJson(w, &types.FileUploadReply{
				Identity: rq.Identity,
				Ext:      rq.Ext,
				Name:     rq.Name,
			})
			return
		}
		// 往COS中存储文件
		cosPath, err := helper.CosUpload(r)
		if err != nil {
			return
		}
		fmt.Println(cosPath)
		req.Name = fileHeader.Filename
		req.Path = cosPath
		req.Size = fileHeader.Size
		req.Ext = path.Ext(fileHeader.Filename)
		req.Hash = hash
		defer file.Close()
		l := logic.NewFileUploadLogic(r.Context(), svcCtx)
		resp, err := l.FileUpload(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
