// hash-passwords 把 employee 表裡還是明文的密碼一次轉成 bcrypt。
// 可重複執行：已經是雜湊的會略過。預設只顯示筆數，加上 -apply 才會寫入。
package main

import (
	"flag"
	"log"

	"github.com/4040www/NativeCloud_HR/config"
	"github.com/4040www/NativeCloud_HR/internal/db"
	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/repository"
	"github.com/4040www/NativeCloud_HR/internal/utils"
)

func main() {
	apply := flag.Bool("apply", false, "實際寫入資料庫")
	flag.Parse()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}
	db.InitPostgres(cfg.Database)

	var employees []model.Employee
	if err := db.DB.Select("employee_id", "password").Find(&employees).Error; err != nil {
		log.Fatal(err)
	}
	pending := 0
	for _, e := range employees {
		if utils.IsPasswordHash(e.Password) {
			continue
		}
		pending++
		if !*apply {
			continue
		}
		hash, err := utils.HashPassword(e.Password)
		if err != nil {
			log.Fatalf("employee %s: %v", e.EmployeeID, err)
		}
		if err := repository.ReplacePassword(e.EmployeeID, e.Password, hash); err != nil {
			log.Fatalf("employee %s: %v", e.EmployeeID, err)
		}
	}
	if *apply {
		log.Printf("完成：%d 筆明文密碼已轉成雜湊（共 %d 位員工）", pending, len(employees))
	} else {
		log.Printf("有 %d 筆明文密碼（共 %d 位員工）。確認已備份後，加上 -apply 執行轉換", pending, len(employees))
	}
}
