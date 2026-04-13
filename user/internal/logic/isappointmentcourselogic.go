package logic

import (
	"context"
	"errors"
	"fmt"
	"time"
	"zgw/ks/chat_room/user/configs"
	"zgw/ks/chat_room/user/internal/svc"
	"zgw/ks/chat_room/user/model"
	"zgw/ks/chat_room/user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type IsAppointmentCourseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIsAppointmentCourseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IsAppointmentCourseLogic {
	return &IsAppointmentCourseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *IsAppointmentCourseLogic) IsAppointmentCourse(in *users.IsAppointmentCourseRequest) (*users.IsAppointmentCourseResponse, error) {
	// todo: add your logic here and delete this line

	var Appointment model.Appointment

	if err := Appointment.FindAppointment(configs.DB, in); err != nil {
		return nil, errors.New("未进行预约")
	}

	var Course model.Course

	if in.Status == 2 {
		if err := Course.FindCourse(configs.DB, in.CourseId); err != nil {
			return nil, errors.New("课程不存在")
		}
		add := Course.StartTime.Add(time.Hour)
		fmt.Println(add)
		if time.Now().Before(add) {
			return nil, errors.New("小于1小时可进行取消预约")
		}
	}

	Appointment.Status = in.Status
	Appointment.Remark = in.Remark
	if err := configs.DB.Save(&Appointment).Error; err != nil {
		return nil, errors.New("更新预约状态失败")
	}
	return &users.IsAppointmentCourseResponse{
		Success: true,
	}, nil
}
