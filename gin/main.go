package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"net/http"
	"time"
)

type User struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     string    `gorm:"type:varchar(45);not null" json:"userId"`
	UserName   string    `gorm:"type:varchar(32);not null" json:"userName"`
	SchoolCode string    `gorm:"type:varchar(5);not null" json:"schoolCode"`
	RealName   string    `gorm:"type:varchar(12);not null" json:"realName"`
	Phone      string    `gorm:"type:varchar(11);not null" json:"phone"`
	Gender     uint8     `gorm:"type:tinyint unsigned;not null" json:"gender"`
	Avatar     string    `gorm:"type:varchar(500);not null" json:"avatar"`
	Signature  string    `gorm:"type:varchar(128);not null" json:"signature"`
	CreateTime time.Time `gorm:"type:datetime;default:CURRENT_TIMESTAMP" json:"createTime"`
	UpdateTime time.Time `gorm:"type:datetime;default:CURRENT_TIMESTAMP;autoUpdateTime" json:"updateTime"`
	IsDeleted  uint8     `gorm:"type:tinyint unsigned;not null" json:"is_deleted"`
}

func (User) TableName() string {
	return "user"
}

func GetUser(c *gin.Context) {
	userId := c.Query("userId")
	var user User
	db.Where("user_id = ?", userId).First(&user)
	if user.UserID != userId || user.ID == 0 || user.IsDeleted == 1 {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func CreateUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err == nil {
		db.Create(&user)
		c.JSON(http.StatusOK, user)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

var db *gorm.DB

func main() {
	dbErr := initDB()
	if dbErr != nil {
		fmt.Println("数据库连接失败！", dbErr)
		return
	}

	r := gin.Default()
	r.GET("/user", GetUser)
	r.POST("/user", CreateUser)
	r.POST("/file", UploadFile)
	err := r.Run()
	if err != nil {
		return
	}
}

// UploadFile 上传文件
func UploadFile(c *gin.Context) {
	file, _ := c.FormFile("file")
	if file != nil {
		err := c.SaveUploadedFile(file, "data/images/"+file.Filename)
		if err == nil {
			c.JSON(http.StatusOK, gin.H{"filename": file.Filename})
			return
		}
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": "上传文件失败"})
}

// initDB 连接数据库
func initDB() (err error) {
	dsn := "root:root@tcp(127.0.0.1:3306)/practise?charset=utf8mb4&parseTime=True&loc=Local"
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接数据库失败:", err)
		return
	}
	return
}
