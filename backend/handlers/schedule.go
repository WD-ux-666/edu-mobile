package handlers

import (
	"net/http"
	"strconv"

	"github.com/WD-ux-666/edu-mobile/backend/config"
	"github.com/WD-ux-666/edu-mobile/backend/models"
	"github.com/gin-gonic/gin"
)

type ScheduleItem struct {
	ID          uint    `json:"id"`
	DayOfWeek   uint8   `json:"day_of_week"`
	StartPeriod uint8   `json:"start_period"`
	EndPeriod   uint8   `json:"end_period"`
	Classroom   string  `json:"classroom"`
	CourseName  string  `json:"course_name"`
	Teacher     string  `json:"teacher"`
	CourseCode  string  `json:"course_code"`
	Credit      float32 `json:"credit"`
}

func GetSchedule(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	week := 15
	if w := c.Query("week"); w != "" {
		if n, err := strconv.Atoi(w); err == nil && n > 0 {
			week = n
		}
	}

	var rows []models.Schedule
	err := config.DB.Preload("Course").
		Where("user_id = ? AND week = ?", userID, week).
		Order("day_of_week ASC, start_period ASC").
		Find(&rows).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 1, "message": "查询课表失败"})
		return
	}

	items := make([]ScheduleItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, ScheduleItem{
			ID:          r.ID,
			DayOfWeek:   r.DayOfWeek,
			StartPeriod: r.StartPeriod,
			EndPeriod:   r.EndPeriod,
			Classroom:   r.Classroom,
			CourseName:  r.Course.Name,
			Teacher:     r.Course.Teacher,
			CourseCode:  r.Course.CourseCode,
			Credit:      r.Course.Credit,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"week": week,
			"list": items,
		},
	})
}
