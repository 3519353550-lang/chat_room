package model

import (
	"gorm.io/gorm"
	"zgw/ks/chat_room/user/users"
)

type Appointment struct {
	gorm.Model
	UserId   int64  `gorm:"type:int(10);not null;comment:用户编号"`
	CourseId int64  `gorm:"type:int(10);not null;comment:课程编号"` //
	Status   int64  `gorm:"type:int(10);default:0;comment:状态(0:待确认,1:已确认,2:已取消)"`
	Remark   string `gorm:"type:varchar(30);comment:备注"`
}

func (a *Appointment) AppointmentCourse(db *gorm.DB) error {
	return db.Create(a).Error
}

func (a *Appointment) FindAppointment(db *gorm.DB, in *users.IsAppointmentCourseRequest) error {
	return db.Where("user_id  = ? AND  course_id = ?", in.UserId, in.CourseId).First(a).Error
}

func (a *Appointment) MyAppointmentCourse(db *gorm.DB, id int64) []*users.MyAppointmentCourse {
	var list []*users.MyAppointmentCourse
	db.Model(&Appointment{}).Where("user_id = ?", id).Find(&list)
	return list
}
