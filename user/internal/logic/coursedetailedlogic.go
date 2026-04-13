package logic

import (
	"context"
	"zgw/ks/chat_room/user/configs"
	"zgw/ks/chat_room/user/internal/svc"
	"zgw/ks/chat_room/user/model"
	"zgw/ks/chat_room/user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type CourseDetailedLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCourseDetailedLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CourseDetailedLogic {
	return &CourseDetailedLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CourseDetailedLogic) CourseDetailed(in *users.CourseDetailedRequest) (*users.CourseDetailedResponse, error) {
	// todo: add your logic here and delete this line
	var CourseModel model.Course

	var list *users.CourseDetailed
	list = CourseModel.CourseDetailed(configs.DB, in, list)

	return &users.CourseDetailedResponse{
		CourseDetailed: list,
	}, nil
}
