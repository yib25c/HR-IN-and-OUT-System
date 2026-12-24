// report_handlers.go
package handlers

import (
	"net/http"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/service"
	"github.com/gin-gonic/gin"
)

// 權限一律依 JWT 的使用者判斷。部門類路徑最後的 :userID 只為了相容既有網址而保留，不會被採信。

func GetMyTodayRecords(c *gin.Context) {
	emp, ok := requireEmployee(c, c.Param("userID"))
	if !ok {
		return
	}
	summary, err := service.GetTodayAttendanceSummary(emp)
	if err != nil {
		internalError(c, err)
		return
	}
	if summary == nil {
		c.JSON(http.StatusOK, gin.H{"message": "no access records today"})
		return
	}
	c.JSON(http.StatusOK, summary)
}

// GetMyHistoryRecords 最近 30 天
func GetMyHistoryRecords(c *gin.Context) {
	emp, ok := requireEmployee(c, c.Param("userID"))
	if !ok {
		return
	}
	now := time.Now()
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	summaries, err := service.GetEmployeeAttendance(emp, tomorrow.AddDate(0, 0, -31), tomorrow)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, summaries)
}

// periodRecords 是個人指定區間查詢與匯出共用的部分。
func periodRecords(c *gin.Context) (*model.Employee, []model.AttendanceSummary, bool) {
	emp, ok := requireEmployee(c, c.Param("userID"))
	if !ok {
		return nil, nil, false
	}
	start, end, ok := parseRange(c, c.Param("startDate"), c.Param("endDate"))
	if !ok {
		return nil, nil, false
	}
	summaries, err := service.GetEmployeeAttendance(emp, start, end)
	if err != nil {
		internalError(c, err)
		return nil, nil, false
	}
	return emp, summaries, true
}

func GetMyPeriodRecords(c *gin.Context) {
	if _, summaries, ok := periodRecords(c); ok {
		c.JSON(http.StatusOK, summaries)
	}
}

func ExportMyRecordsCSV(c *gin.Context) {
	if emp, summaries, ok := periodRecords(c); ok {
		sendCSV(c, service.ToExportRows(emp, summaries))
	}
}

func ExportMyRecordsPDF(c *gin.Context) {
	if emp, summaries, ok := periodRecords(c); ok {
		sendPDF(c, service.ToExportRows(emp, summaries))
	}
}

func GetThisMonthTeam(c *gin.Context) {
	department := c.Param("department")
	if !requireDepartment(c, department) {
		return
	}
	reports, err := service.GetMonthlyTeamReports(department, parseCount(c, "months", 24))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, reports)
}

func GetThisWeekTeam(c *gin.Context) {
	department := c.Param("department")
	if !requireDepartment(c, department) {
		return
	}
	reports, err := service.GetWeeklyTeamReports(department, parseCount(c, "weeks", 53))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, reports)
}

func GetCustomPeriodTeam(c *gin.Context) {
	department := c.Param("department")
	if !requireDepartment(c, department) {
		return
	}
	start, end, ok := parseRange(c, c.Param("startDate"), c.Param("endDate"))
	if !ok {
		return
	}
	report, err := service.GetTeamReport(department, start, end)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, report)
}

func GetAlertList(c *gin.Context) {
	if !requireManager(c) {
		return
	}
	start, end, ok := parseRange(c, c.Param("startDate"), c.Param("endDate"))
	if !ok {
		return
	}
	list, err := service.GenerateAlertList(currentUser(c), start, end)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}

func GetInChargeDepartments(c *gin.Context) {
	if c.Param("userID") != currentUser(c).EmployeeID {
		forbidden(c)
		return
	}
	departments, err := service.GetManagedDepartments(currentUser(c))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, departments)
}

// GetMyDepartments 使用者自己所在的部門代碼
func GetMyDepartments(c *gin.Context) {
	user := currentUser(c)
	if c.Param("userID") != user.EmployeeID {
		forbidden(c)
		return
	}
	departments := []string{}
	if user.OrganizationID != "" {
		departments = append(departments, user.OrganizationID)
	}
	c.JSON(http.StatusOK, departments)
}

func departmentRows(c *gin.Context, department, startDate, endDate string) ([]model.DepartmentAttendance, bool) {
	if !requireDepartment(c, department) {
		return nil, false
	}
	start, end, ok := parseRange(c, startDate, endDate)
	if !ok {
		return nil, false
	}
	rows, err := service.GetDepartmentAttendance(department, start, end)
	if err != nil {
		internalError(c, err)
		return nil, false
	}
	return rows, true
}

func rowsFromPath(c *gin.Context) ([]model.DepartmentAttendance, bool) {
	return departmentRows(c, c.Param("department"), c.Param("startDate"), c.Param("endDate"))
}

func rowsFromQuery(c *gin.Context) ([]model.DepartmentAttendance, bool) {
	return departmentRows(c, c.Query("department"), c.Query("fromDate"), c.Query("toDate"))
}

func ExportSummaryCSV(c *gin.Context) {
	if rows, ok := rowsFromPath(c); ok {
		sendCSV(c, rows)
	}
}

func ExportSummaryPDF(c *gin.Context) {
	if rows, ok := rowsFromPath(c); ok {
		sendPDF(c, rows)
	}
}

func FilterAttendanceSummary(c *gin.Context) {
	if rows, ok := rowsFromQuery(c); ok {
		c.JSON(http.StatusOK, rows)
	}
}

func ExportAttendanceSummaryCSV(c *gin.Context) {
	if rows, ok := rowsFromQuery(c); ok {
		sendCSV(c, rows)
	}
}

func ExportAttendanceSummaryPDF(c *gin.Context) {
	if rows, ok := rowsFromQuery(c); ok {
		sendPDF(c, rows)
	}
}

func sendCSV(c *gin.Context, rows []model.DepartmentAttendance) {
	data, err := service.RenderCSV(rows)
	sendFile(c, "summary.csv", "text/csv; charset=utf-8", data, err)
}

func sendPDF(c *gin.Context, rows []model.DepartmentAttendance) {
	data, err := service.RenderPDF(rows)
	sendFile(c, "summary.pdf", "application/pdf", data, err)
}

func sendFile(c *gin.Context, name, contentType string, data []byte, err error) {
	if err != nil {
		internalError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+name)
	c.Data(http.StatusOK, contentType, data)
}
