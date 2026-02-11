package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	UserAccount  string         `json:"userAccount" gorm:"uniqueIndex;size:64;not null"`
	UserEmail    string         `json:"userEmail" gorm:"size:128"`
	UserPassword string         `json:"-" gorm:"size:128;not null"`
	UserName     string         `json:"userName" gorm:"size:64"`
	UserAvatar   string         `json:"userAvatar" gorm:"size:512"`
	UserProfile  string         `json:"userProfile" gorm:"size:512"`
	UserRole     string         `json:"userRole" gorm:"size:16;default:user"`
	CreatedAt    time.Time      `json:"createTime"`
	UpdatedAt    time.Time      `json:"updateTime"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (User) TableName() string {
	return "user"
}

type Question struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:128;not null"`
	Content     string         `json:"content" gorm:"type:text"`
	Tags        string         `json:"tags" gorm:"type:text"`
	Answer      string         `json:"answer" gorm:"type:text"`
	SubmitNum   int            `json:"submitNum"`
	AcceptedNum int            `json:"acceptedNum"`
	JudgeCase   string         `json:"judgeCase" gorm:"type:text"`
	JudgeConfig string         `json:"judgeConfig" gorm:"type:text"`
	ThumbNum    int            `json:"thumbNum"`
	FavourNum   int            `json:"favourNum"`
	UserID      uint           `json:"userId" gorm:"index"`
	CreatedAt   time.Time      `json:"createTime"`
	UpdatedAt   time.Time      `json:"updateTime"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Question) TableName() string {
	return "question"
}

type QuestionSubmit struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Language   string         `json:"language" gorm:"size:32"`
	Code       string         `json:"code" gorm:"type:text"`
	JudgeInfo  string         `json:"judgeInfo" gorm:"type:text"`
	Status     int            `json:"status"`
	QuestionID uint           `json:"questionId" gorm:"index"`
	UserID     uint           `json:"userId" gorm:"index"`
	CreatedAt  time.Time      `json:"createTime"`
	UpdatedAt  time.Time      `json:"updateTime"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

func (QuestionSubmit) TableName() string {
	return "question_submit"
}
