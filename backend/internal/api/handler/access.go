package handlers

import (
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/repository"
	"github.com/gin-gonic/gin"
)

const (
	currentUserKey = "current_user"
	maxRangeDays   = 366
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

func IsUUID(s string) bool { return uuidPattern.MatchString(s) }

// SetCurrentUser 由 JWTMiddleware 呼叫。
func SetCurrentUser(c *gin.Context, user *model.Employee) { c.Set(currentUserKey, user) }

func currentUser(c *gin.Context) *model.Employee {
	return c.MustGet(currentUserKey).(*model.Employee)
}

// internalError 把細節寫進 log，不把資料庫錯誤訊息回給使用者。
func internalError(c *gin.Context, err error) {
	log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
}

func forbidden(c *gin.Context) {
	c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
}

// 下面的 require* / parse* 失敗時已經寫好回應，呼叫端看到 false 直接 return。

// requireEmployee 檢查目前使用者能不能看這位員工。查無此人也回 403，不透露員工是否存在。
func requireEmployee(c *gin.Context, id string) (*model.Employee, bool) {
	if !IsUUID(id) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid employee ID"})
		return nil, false
	}
	target, err := repository.GetEmployeeByID(id)
	if err != nil {
		internalError(c, err)
		return nil, false
	}
	if target == nil || !currentUser(c).CanView(target) {
		forbidden(c)
		return nil, false
	}
	return target, true
}

func requireDepartment(c *gin.Context, department string) bool {
	if department == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "department is required"})
		return false
	}
	if !currentUser(c).ManagesDepartment(department) {
		forbidden(c)
		return false
	}
	return true
}

func requireManager(c *gin.Context) bool {
	if !currentUser(c).IsManager {
		forbidden(c)
		return false
	}
	return true
}

// parseRange 解析 YYYY-MM-DD 起訖日（含結束日），回傳 [start, end)。
// 必須限制長度：部門報表會為每人每天產生一列，缺少起始日時曾經一次回傳上百 MB。
func parseRange(c *gin.Context, startDate, endDate string) (start, end time.Time, ok bool) {
	start, err1 := time.ParseInLocation("2006-01-02", startDate, time.Local)
	last, err2 := time.ParseInLocation("2006-01-02", endDate, time.Local)
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dates must be YYYY-MM-DD"})
		return start, end, false
	}
	if last.Before(start) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "End date is before start date"})
		return start, end, false
	}
	end = last.AddDate(0, 0, 1)
	if end.After(start.AddDate(0, 0, maxRangeDays)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Date range must not exceed 366 days"})
		return start, end, false
	}
	return start, end, true
}

// parseCount 解析「最近幾個月 / 幾週」，不合法時為 1，並限制上限。
func parseCount(c *gin.Context, name string, limit int) int {
	n, err := strconv.Atoi(c.Query(name))
	if err != nil || n < 1 {
		return 1
	}
	return min(n, limit)
}
