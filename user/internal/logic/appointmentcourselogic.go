package logic

import (
	"context"
	"errors"
	"zgw/ks/chat_room/user/configs"
	"zgw/ks/chat_room/user/internal/svc"
	"zgw/ks/chat_room/user/model"
	"zgw/ks/chat_room/user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type AppointmentCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAppointmentCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AppointmentCourseLogic {
	return &AppointmentCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AppointmentCourseLogic) AppointmentCourse(in *users.AppointmentCourseRequest) (*users.AppointmentCourseResponse, error) {
	// todo: add your logic here and delete this line
	Appointment := model.Appointment{
		UserId:   in.UserId,
		CourseId: in.CourseId,
	}

	if err := Appointment.AppointmentCourse(configs.DB); err != nil {
		return nil, errors.New("预约课程失败")
	}

	return &users.AppointmentCourseResponse{
		Success: true,
	}, nil
}
