// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"zgw/ks/chat_room/user/users"

	"zgw/ks/chat_room/api/internal/svc"
	"zgw/ks/chat_room/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourseDetailedLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCourseDetailedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourseDetailedLogic {
	return &CourseDetailedLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CourseDetailedLogic) CourseDetailed(req *types.CourseDetailedRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.CourseDetailed(l.ctx, &users.CourseDetailedRequest{
		CourseId: req.CourseId,
	})
	if err != nil {
		return &types.Response{
			Data: nil,
			Msg:  err.Error(),
			Code: 400,
		}, nil
	}
	return &types.Response{
		Data: data,
		Msg:  "success",
		Code: 200,
	}, nil
}
