package handlers

import (
	"net/http"

	"github.com/4040www/NativeCloud_HR/internal/service"
	"github.com/gin-gonic/gin"
)

func OvertimeOrLateCheck(c *gin.Context) {
	if !requireManager(c) {
		return
	}
	problems, err := service.FindProblematicEmployees(currentUser(c))
	if err != nil {
		internalError(c, err)
		return
	}
	if problems == nil {
		c.JSON(http.StatusOK, gin.H{"message": "本月無異常員工"})
		return
	}
	c.JSON(http.StatusOK, problems)
}

func NotifyManagerTooManyLate(c *gin.Context) {
	notify(c, service.NotifyManagerLate)
}

func NotifyHRExceedOvertime(c *gin.Context) {
	notify(c, service.NotifyHROvertime)
}

func notify(c *gin.Context, check func(employeeID string) (string, error)) {
	var req struct {
		EmployeeID string `json:"employee_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if !requireManager(c) {
		return
	}
	emp, ok := requireEmployee(c, req.EmployeeID)
	if !ok {
		return
	}
	message, err := check(emp.EmployeeID)
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": message})
}
