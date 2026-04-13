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

type AppointmentCourseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAppointmentCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AppointmentCourseLogic {
	return &AppointmentCourseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AppointmentCourseLogic) AppointmentCourse(req *types.AppointmentCourseRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.AppointmentCourse(l.ctx, &users.AppointmentCourseRequest{
		CourseId: req.CourseId,
		UserId:   req.UserId,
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
