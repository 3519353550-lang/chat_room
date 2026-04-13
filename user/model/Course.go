package model

import (
	"gorm.io/gorm"
	"time"
	"zgw/ks/chat_room/user/users"
)

type Course struct {
	gorm.Model
	Name      string    `gorm:"type:varchar(30);not null;comment:课程名称"`
	Price     float64   `gorm:"type:double(10,2);not null;comment:课程价格"`
	StartTime time.Time `gorm:"type:datetime;comment:开始时间"`
	EndTime   time.Time `gorm:"type:datetime;comment:结束时间"`
}

func (c *Course) CourseDetailed(db *gorm.DB, in *users.CourseDetailedRequest, list *users.CourseDetailed) *users.CourseDetailed {
	db.Model(&Course{}).Where("id = ?", in.CourseId).Find(&list)

	return &users.CourseDetailed{
		Name:      list.Name,
		Price:     list.Price,
		StartTime: list.StartTime,
		EndTime:   list.EndTime,
	}
}

func (c *Course) FindCourse(db *gorm.DB, id int64) error {
	return db.Where("id = ?", id).First(c).Error
}
