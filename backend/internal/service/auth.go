package service

import (
	"errors"
	"log"

	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/repository"
	"github.com/4040www/NativeCloud_HR/internal/utils"
)

var ErrInvalidCredentials = errors.New("email or password incorrect")

// 用 email 和密碼驗證登入，成功回傳使用者資訊與 JWT token
func AuthenticateUser(email, password string) (*model.Employee, string, error) {
	candidates, err := repository.GetEmployeesByEmail(email)
	if err != nil {
		return nil, "", err
	}
	if len(candidates) == 0 {
		utils.BurnPasswordCheck(password)
		return nil, "", ErrInvalidCredentials
	}

	for i := range candidates {
		user := &candidates[i]
		ok, needsRehash := utils.CheckPassword(user.Password, password)
		if !ok {
			continue
		}
		if needsRehash {
			upgradePassword(user, password)
		}
		token, err := utils.GenerateJWT(user)
		if err != nil {
			return nil, "", err
		}
		return user, token, nil
	}
	return nil, "", ErrInvalidCredentials
}

// upgradePassword 把舊的明文密碼換成雜湊；失敗不影響這次登入，下次登入會再試。
func upgradePassword(user *model.Employee, password string) {
	hash, err := utils.HashPassword(password)
	if err == nil {
		err = repository.ReplacePassword(user.EmployeeID, user.Password, hash)
	}
	if err != nil {
		log.Printf("password upgrade failed for employee %s: %v", user.EmployeeID, err)
	}
}
