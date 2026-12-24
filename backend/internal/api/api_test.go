package api

// 整合測試：需要一個可以清空的 Postgres，設定 TEST_DB_PORT 等變數才會執行（見 backend/README.md）。

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/4040www/NativeCloud_HR/config"
	handlers "github.com/4040www/NativeCloud_HR/internal/api/handler"
	"github.com/4040www/NativeCloud_HR/internal/db"
	"github.com/4040www/NativeCloud_HR/internal/utils"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	ann   = "00000000-0000-0000-0000-00000000000a" // 會計部員工，密碼仍是舊的明文
	bob   = "00000000-0000-0000-0000-00000000000b" // 工程部員工
	cto   = "00000000-0000-0000-0000-00000000000c" // CTO，管 L12 底下
	ghost = "99999999-0000-0000-0000-000000000000"
)

type client struct {
	t       *testing.T
	h       http.Handler
	token   string
	queries *int
}

func (c client) do(method, path, body string, want int) string {
	c.t.Helper()
	*c.queries = 0
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	if w.Code != want {
		c.t.Errorf("%s %s = %d, want %d: %.200s", method, path, w.Code, want, w.Body)
	}
	return w.Body.String()
}

func (c client) login(email, password string) client {
	c.t.Helper()
	var resp struct{ Token string }
	body := c.do("POST", "/api/auth/login", `{"email":"`+email+`","password":"`+password+`"}`, 200)
	if strings.Contains(strings.ToLower(body), `"password"`) || strings.Contains(body, password) {
		c.t.Errorf("login response leaks the password: %s", body)
	}
	_ = json.Unmarshal([]byte(body), &resp)
	c.token = resp.Token
	return c
}

func setup(t *testing.T) client {
	port, err := strconv.Atoi(os.Getenv("TEST_DB_PORT"))
	if err != nil {
		t.Skip("TEST_DB_PORT not set")
	}
	loc, err := time.LoadLocation("Asia/Taipei")
	if err != nil {
		t.Fatal(err)
	}
	time.Local = loc
	config.JWTSecret = []byte("integration-test-secret")
	db.InitPostgres(config.DatabaseConfig{
		Host: "127.0.0.1", Port: port, SSLMode: "disable",
		User: os.Getenv("TEST_DB_USER"), Password: os.Getenv("TEST_DB_PASSWORD"), Name: os.Getenv("TEST_DB_NAME"),
	})
	run := func(q string, args ...any) {
		t.Helper()
		if err := db.DB.Exec(q, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"../../schema.sql", "../../migrations/001_hardening.sql", "../../migrations/001_hardening.sql"} {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		run(string(sql))
	}
	hash, _ := utils.HashPassword("pw-hash")
	run(`INSERT INTO organization VALUES ('L1','CEO'),('L110','Accounting'),('L12','CTO'),('L120','Eng'),('L121','IT')`)
	run(`INSERT INTO employee(employee_id,first_name,last_name,is_manager,password,email,organization_id) VALUES
		(?,'Ann','A',false,'plain-pw','a@x.test','L110'),
		(?,'Bob','B',false,?,'b@x.test','L120'),
		(?,'Cat','C',true,?,'c@x.test','L12')`, ann, bob, hash, cto, hash)
	run(`INSERT INTO employee(first_name,last_name,password,email,organization_id)
		SELECT 'E','N','x','e'||g||'@x.test','L121' FROM generate_series(1,500) g`)
	// Bob 十一月 20 個工作天，08:00–17:00：實際 180 小時、加班 20 小時
	for _, punch := range [][2]string{{"IN", "08:00"}, {"OUT", "17:00"}} {
		run(`INSERT INTO access_log(employee_id,access_time,direction,gate_name,access_result)
			SELECT ?, d + ?::time, ?, 'G-'||?, 'Admitted'
			FROM generate_series('2026-11-02'::timestamp,'2026-11-27','1 day') d WHERE extract(isodow from d) < 6`,
			bob, punch[1], punch[0], punch[0])
	}
	// 隔月 1 號 00:00 的紀錄不可算進十一月
	run(`INSERT INTO access_log(employee_id,access_time,direction,gate_name,access_result) VALUES
		(?, '2026-12-01 00:00','IN','G','Admitted'),
		(?, '2026-10-05 08:00','IN','G','Denied'), (?, '2026-10-05 17:00','OUT','G','Denied')`, bob, ann, ann)
	run(`INSERT INTO access_log(employee_id,access_time,direction,gate_name,access_result)
		VALUES (?, ?, 'IN', 'Today', 'success')`, bob, time.Now())

	n := 0
	count := func(*gorm.DB) { n++ }
	_ = db.DB.Callback().Query().After("gorm:query").Register("count", count)
	_ = db.DB.Callback().Row().After("gorm:row").Register("count", count)

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	SetupRoutes(r)
	return client{t: t, h: r, queries: &n}
}

func TestAPI(t *testing.T) {
	c := setup(t)

	// 登入
	c.do("GET", "/api/report/myRecords/"+bob, "", 401)
	staff := c.login("A@x.test", "plain-pw")
	var stored string
	db.DB.Raw("SELECT password FROM employee WHERE employee_id = ?", ann).Scan(&stored)
	if !utils.IsPasswordHash(stored) {
		t.Error("plaintext password was not upgraded on login")
	}
	staff = c.login("a@x.test", "plain-pw") // 升級後同一組密碼仍可登入
	c.do("POST", "/api/auth/login", `{"email":"a@x.test","password":"`+stored+`"}`, 401)
	engineer := c.login("b@x.test", "pw-hash")
	manager := c.login("c@x.test", "pw-hash")

	// 一般員工只能看自己
	period := "/2026-11-01/2026-11-30"
	for _, p := range []string{
		"/myRecords/" + bob, "/historyRecords/" + bob, "/historyRecords/" + bob + period,
		"/historyRecords/" + ghost, "/historyExportCSV/" + bob + period, "/historyExportPDF/" + bob + period,
		"/thisMonth/L120/" + ann, "/thisWeek/L110/" + ann, "/PeriodTime/L120" + period + "/" + ann,
		"/AlertList" + period + "/" + ann, "/inChargeDepartment/" + ghost, "/myDepartments/" + bob,
		"/summaryExportCSV/L120" + period + "/" + ann, "/summaryExportPDF/L120" + period + "/" + ann,
		"/attendanceSummary?department=L120&fromDate=2026-11-01&toDate=2026-11-02",
		"/attendanceExportCSV?department=L110&fromDate=2026-11-01&toDate=2026-11-02",
		"/attendanceExportPDF?department=L120&fromDate=2026-11-01&toDate=2026-11-02",
		// 冒用主管的 userID 也沒用
		"/PeriodTime/L120" + period + "/" + cto,
	} {
		staff.do("GET", "/api/report"+p, "", 403)
	}
	staff.do("GET", "/api/notify/warning", "", 403)
	staff.do("POST", "/api/notify/late", `{"employee_id":"`+ann+`"}`, 403)
	if got := staff.do("GET", "/api/report/inChargeDepartment/"+ann, "", 200); got != "[]" {
		t.Errorf("staff in charge of %s", got)
	}
	if got := engineer.do("GET", "/api/report/historyExportCSV/"+bob+period, "", 200); strings.Count(got, "\n") != 21 {
		t.Errorf("own export should have header + 20 days:\n%s", got)
	}
	engineer.do("GET", "/api/report/historyExportPDF/"+bob+period, "", 200)

	// 主管只能看自己管的部門
	manager.do("GET", "/api/report/historyRecords/"+ann, "", 403)
	manager.do("GET", "/api/report/thisMonth/L110/"+cto, "", 403)
	manager.do("GET", "/api/report/thisMonth/L1/"+cto, "", 403)
	if got := manager.do("GET", "/api/report/inChargeDepartment/"+cto, "", 200); got != `["CTO","Eng","IT"]` {
		t.Errorf("manager departments = %s", got)
	}

	// 數字正確
	if got := manager.do("GET", "/api/report/PeriodTime/L120"+period+"/"+cto, "", 200); got !=
		`{"TotalWorkHours":180,"TotalOTHours":20,"OTHoursPerson":20,"OTHeadcounts":1}` {
		t.Errorf("team report = %s", got)
	}
	if got := engineer.do("GET", "/api/report/historyRecords/"+bob+"/2026-11-02/2026-11-02", "", 200); got !=
		`[{"date":"2026-11-02","name":"Bob B","clock_in_time":"08:00","clock_out_time":"17:00","clock_in_gate":"G-IN","clock_out_gate":"G-OUT","status":"On Time"}]` {
		t.Errorf("history = %s", got)
	}
	if got := staff.do("GET", "/api/report/historyRecords/"+ann+"/2026-10-05/2026-10-05", "", 200); got != "[]" {
		t.Errorf("denied swipes counted: %s", got)
	}
	if got := engineer.do("GET", "/api/report/myRecords/"+bob, "", 200); !strings.Contains(got, `"clock_in_gate":"Today"`) {
		t.Errorf("today = %s", got)
	}

	// 查詢數不隨員工數成長（1 次是載入目前使用者）
	manager.do("GET", "/api/report/AlertList"+period+"/"+cto, "", 200)
	if *c.queries > 3 {
		t.Errorf("alert list used %d queries for 500 employees", *c.queries)
	}
	manager.do("GET", "/api/notify/warning", "", 200)
	if *c.queries > 2 {
		t.Errorf("warning used %d queries", *c.queries)
	}
	var reports []any
	_ = json.Unmarshal([]byte(manager.do("GET", "/api/report/thisMonth/L120/"+cto+"?months=999999", "", 200)), &reports)
	if len(reports) != 24 {
		t.Errorf("months not capped: %d", len(reports))
	}

	// 不合法的輸入
	for _, q := range []string{"toDate=2026-12-25", "fromDate=0001-01-01&toDate=2026-12-25", "fromDate=2026-12-02&toDate=2026-12-01", "fromDate=x&toDate=y"} {
		manager.do("GET", "/api/report/attendanceSummary?department=L120&"+q, "", 400)
	}
	if got := staff.do("GET", "/api/report/myRecords/abc", "", 400); strings.Contains(got, "SQLSTATE") {
		t.Errorf("database error leaked: %s", got)
	}

	// 帳號刪除後 token 立即失效
	db.DB.Exec("DELETE FROM access_log WHERE employee_id = ?", ann)
	if err := db.DB.Exec("DELETE FROM employee WHERE employee_id = ?", ann).Error; err != nil {
		t.Fatal(err)
	}
	staff.do("GET", "/api/report/historyRecords/"+ann, "", 401)

	// 登入限流
	for i := 0; i < 5; i++ {
		c.do("POST", "/api/auth/login", `{"email":"b@x.test","password":"nope"}`, 401)
	}
	c.do("POST", "/api/auth/login", `{"email":"b@x.test","password":"pw-hash"}`, 429)

	// 資料庫層的防線
	if db.DB.Exec(`INSERT INTO employee(first_name,last_name,password,email) VALUES ('x','x','x','B@X.TEST')`).Error == nil {
		t.Error("duplicate email accepted")
	}
	if db.DB.Exec(`INSERT INTO access_log(employee_id,access_time,direction) VALUES (?, now(), 'in')`, bob).Error == nil {
		t.Error("lowercase direction accepted")
	}
}

func TestClockForwarding(t *testing.T) {
	status := http.StatusAccepted
	var key, body string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		key, body = r.Header.Get("X-Device-Key"), string(b)
		w.WriteHeader(status)
	}))
	defer upstream.Close()

	cfg := &config.Config{}
	cfg.MessageQueue.URL = upstream.URL
	handlers.Init(cfg)
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	SetupRoutes(r)

	send := func(payload string) int {
		req := httptest.NewRequest("POST", "/api/clock/", strings.NewReader(payload))
		req.Header.Set("X-Device-Key", "gate-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	if got := send(`{"a":1}`); got != 202 || key != "gate-key" || body != `{"a":1}` {
		t.Fatalf("forward: %d key=%q body=%q", got, key, body)
	}
	for upstreamStatus, want := range map[int]int{401: 401, 400: 400, 503: 503, 500: 502} {
		status = upstreamStatus
		if got := send(`{}`); got != want {
			t.Errorf("upstream %d → %d, want %d", upstreamStatus, got, want)
		}
	}
	if got := send(strings.Repeat("x", 100<<10)); got != 400 {
		t.Errorf("oversized body = %d", got)
	}
}
