package controllers

import (
	"errors"
	"go_web/global"
	"go_web/models"
	"go_web/response"
	"go_web/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type authInput struct {
	Name     string `json:"name"`
	Pwd      string `json:"pwd"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a authInput) account() string {
	if a.Username != "" {
		return a.Username
	}
	return a.Name
}

func (a authInput) secret() string {
	if a.Password != "" {
		return a.Password
	}
	return a.Pwd
}

func Login(c *gin.Context) {
	var input authInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c)
		return
	}

	name := input.account()
	pwd := input.secret()
	if name == "" || pwd == "" {
		response.BadRequest(c)
		return
	}

	var user models.User
	if err := global.Db.Where("name = ?", name).Take(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Unauthorized(c, "invalid username or password")
			return
		}
		response.Baddb(c)
		return
	}

	if !utils.CheckPwd(user.Pwd, pwd) {
		response.Unauthorized(c, "invalid username or password")
		return
	}

	token, err := utils.GenerateJWT(name)
	if err != nil {
		response.InternalServerError(c, "failed to generate token")
		return
	}

	response.Token(c, token)
}

func Register(c *gin.Context) {
	var input authInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c)
		return
	}

	name := input.account()
	pwd := input.secret()
	if name == "" || pwd == "" {
		response.BadRequest(c)
		return
	}

	var existing models.User
	if err := global.Db.Where("name = ?", name).Take(&existing).Error; err == nil {
		response.Conflict(c, "user already exists")
		return
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		response.Baddb(c)
		return
	}

	hashPwd, err := utils.HashPwd(pwd)
	if err != nil {
		response.InternalServerError(c, "failed to hash password")
		return
	}

	user := models.User{
		Name: name,
		Pwd:  hashPwd,
	}
	if err := global.Db.Create(&user).Error; err != nil {
		response.Baddb(c)
		return
	}

	token, err := utils.GenerateJWT(name)
	if err != nil {
		response.InternalServerError(c, "failed to generate token")
		return
	}

	response.Token(c, token)
}

func Logout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		response.Unauthorized(c, "token required")
		return
	}

	ttl, err := utils.TokenRemainingTTL(token)
	if err != nil {
		response.Unauthorized(c, "invalid token")
		return
	}

	if err := global.RedisDB.Set(c.Request.Context(), utils.TokenBlacklistKey(token), "1", ttl).Err(); err != nil {
		response.InternalServerError(c, "failed to logout")
		return
	}

	response.SuccessRequest(c)
}
