package logic

import (
	"context"
	"zgw/ks/chat_room/user/configs"
	"zgw/ks/chat_room/user/model"

	"zgw/ks/chat_room/user/internal/svc"
	"zgw/ks/chat_room/user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type MyAppointmentCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewMyAppointmentCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MyAppointmentCourseLogic {
	return &MyAppointmentCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *MyAppointmentCourseLogic) MyAppointmentCourse(in *users.MyAppointmentCourseRequest) (*users.MyAppointmentCourseResponse, error) {
	// todo: add your logic here and delete this line
	var MyAppointmentCourseModel model.Appointment
	list := MyAppointmentCourseModel.MyAppointmentCourse(configs.DB, in.UserId)

	return &users.MyAppointmentCourseResponse{
		MyAppointmentCourse: list,
	}, nil
}
