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

type MyAppointmentCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMyAppointmentCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MyAppointmentCourseLogic {
	return &MyAppointmentCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MyAppointmentCourseLogic) MyAppointmentCourse(req *types.MyAppointmentCourseRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.MyAppointmentCourse(l.ctx, &users.MyAppointmentCourseRequest{
		UserId: req.UserId,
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
