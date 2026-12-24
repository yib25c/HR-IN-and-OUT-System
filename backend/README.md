# NativeCloud_HR 系統架構與運作流程

本專案是針對公司員工考勤與門禁系統設計的後端架構，主要包含以下幾個模組與層次，旨在實現高效、可擴展、並且高可用的系統架構。

## 目錄

1. [後端系統架構說明](#後端系統架構說明)
2. [API 層](#api-層)
3. [Message Queue 層 (Kafka / NATS)](#message-queue-層-kafka--nats)
4. [資料庫相關 (PostgreSQL / Redis)](#資料庫相關-postgresql--redis)
5. [系統架構](#系統架構)
6. [異常處理與報表](#異常處理與報表)

## 1. 後端系統架構說明
```
📦 employee-access-system
│── 📂 cmd                  # 入口點
│   ├── 📝 main.go          # 主要執行程式
│── 📂 config               # 設定檔
│   ├── 📝 config.go        # 設定加載邏輯
│   ├── 📝 config.yaml      # 設定檔案 (GCP, DB, Kafka 連線)
│   ├── 📝 .env             # 環境變數
│── 📂 internal             # 核心業務邏輯
│   ├── 📂 api              # API 層
│   │   ├── 📂 handlers.go  # HTTP 請求處理
│   │   │   ├── 📝 auth.go      # 身分驗證
│   │   │   ├── 📝 clock.go     # 打卡
│   │   │   ├── 📝 notify.go    # 提醒通知
│   │   │   ├── 📝 report.go    # 報表生成
│   │   ├── 📂 routes.go  # HTTP 請求處理
│   │   │   ├── 📝 auth_routes.go      # 身分驗證路徑
│   │   │   ├── 📝 clock_routes.go     # 打卡路徑
│   │   │   ├── 📝 notify_routes.go    # 提醒通知路徑
│   │   │   ├── 📝 report_routes.go    # 報表生成路徑
│   │   ├── 📝 middleware.go# 身分驗證中介軟體
│   │   ├── 📝 router.go    # 設定 API 路由 (Echo/Gin)
│   ├── 📂 db               # 資料庫初始化
│   │   ├── 📝 postgres.go  # PostgreSQL 連線
│   ├── 📂 data             # 資料庫初始化
│   │   ├── 📝 add_fake_data.py     # 新增假資料
│   │   ├── 📝 create_table.py      # 新增資料表
│   │   ├── 📝 get_employee_data.py # 獲得資料
│   │   ├── 📝 requirements.txt     # 套件要求
│   ├── 📂 messageQueue     # 負責消息隊列操作
│   │   ├── 📝 kafka.go     # Kafka 配置與生產者
│   │   ├── 📝 producer.go  # 發送消息的生產者
│   │   ├── 📝 consumer.go  # 接收消息的消費者
│   ├── 📂 repository       # 資料存取層
│   │   │   ├── 📝 user_repo.go      # 身分驗證數據存取
│   │   │   ├── 📝 clock_repo.go     # 打卡數據存取
│   │   │   ├── 📝 notify_repo.go    # 提醒通知數據存取
│   │   │   ├── 📝 report_repo.go    # 報表生成數據存取
│   ├── 📂 service          # 服務層（業務邏輯）
│   │   │   ├── 📝 auth.go      # 身分驗證服務
│   │   │   ├── 📝 clock.go     # 打卡服務
│   │   │   ├── 📝 notify.go    # 提醒通知服務
│   │   │   ├── 📝 report.go    # 報表生成服務
│   ├── 📂 utils            # 通用工具
│   │   ├── 📝 jwt.go       # token 管理
│── 📂 docs                 # 文件
│   ├── 📝 API.md           # API 說明文件
│   ├── 📝 architecture.md  # 系統架構說明
│   ├── 📝 GCP_deployment.md# 上雲說明
├── Dockerfile       # 容器化設定
├── docker-compose.yml # 本地測試環境
│── go.mod                  # Golang 依賴管理
│── go.sum                  # Golang 依賴鎖定
│── README.md               # 專案說明文件
```

---

## 2. 專案開啟（使用 Docker）

若要快速啟動 `NativeCloud_HR` 專案的開發環境，建議使用 Docker 來建立本地測試環境。以下是步驟說明。

### 2.1. 安裝 Docker 與 Docker Compose

#### macOS / Windows：

若你是使用 macOS 或 Windows，**必須安裝並開啟 Docker Desktop** 才能運行 Docker 容器。

請依照以下步驟進行：

1. 前往 [Docker Desktop 官網](https://www.docker.com/products/docker-desktop/) 下載並安裝對應作業系統的 Docker Desktop。
2. 安裝完成後，**請確認 Docker Desktop 已啟動**，並可正常執行容器。
3. Docker Compose 通常會隨 Docker Desktop 一起安裝，無需額外安裝。

> 💡 **注意**：如未啟動 Docker Desktop，執行 `docker-compose up --build` 可能會出現找不到 Docker daemon 的錯誤。

####  Linux：

本專案已在 Linux 環境中測試通過，**不需要額外安裝 Docker Desktop**，只需安裝 Docker Engine 與 Docker Compose 即可。

請參考以下官方指引安裝：

* 安裝 Docker：[Docker 安裝指南](https://docs.docker.com/engine/install/)
* 安裝 Docker Compose：[Docker Compose 安裝指南](https://docs.docker.com/compose/install/)

### 2.2. 安裝 Go 環境

請確保系統已安裝 [Go](https://go.dev/doc/install) 並設置好環境變數。

⚠️ **建議在「本機終端機」執行 `go mod tidy`，不要在 VS Code 內建終端機執行，避免依賴拉取錯誤。**

```bash
go version   # 確認 Go 已正確安裝
```

### 2.3. 克隆專案

將專案代碼克隆到本地端：

```bash
git clone https://github.com/4040www/NativeCloud_HR.git
cd NativeCloud_HR
```

### 2.4. 配置 `.env` 環境變數

請在 `config/` 資料夾下**直接建立一個 `.env` 檔案**，不可放在 `.env/` 子資料夾中。

你可以參考 `config/.env.example` 來設定：

```bash
cp config/.env.example config/.env
openssl rand -hex 32   # 產生 JWT_SECRET
```

| 變數 | 說明 |
| --- | --- |
| `DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_NAME` | 資料庫連線 |
| `DB_SSLMODE` | `prefer`（預設）；正式環境請用 `require` 或 `verify-full` |
| `JWT_SECRET` | 必填。曾經寫在 repo 裡的舊值會被拒絕 |
| `CLOCK_SERVICE_URL` | Kafka 服務的打卡接口，覆蓋 `config.yaml` 的 `messageQueue.url` |
| `CORS_ALLOWED_ORIGINS` | 前端網域，逗號分隔；預設允許全部，正式環境請設定 |
| `TRUSTED_PROXIES` | 前面有反向代理時填它的 IP，登入限流才會看到真正的來源 IP |
| `APP_TIMEZONE` | 預設 `Asia/Taipei` |

### 2.5. 下載依賴並啟動 Docker 容器

```bash
go mod tidy
docker-compose up --build
```

此命令會根據 `docker-compose.yml` 配置，建立並啟動容器，包含：

* API server
* PostgreSQL 資料庫
* Kafka message queue（如有）

### 2.6. 訪問應用

* 本地 API 端點：`http://localhost:8080`
* 健康檢查 API：`http://localhost:8080/api/status`

你可使用 Postman 等工具測試 API，包含：

* 身分驗證
* 打卡功能
* 提醒通知
* 報表生成等

### 2.7. 資料庫

全新的資料庫：執行 `python data/create_table.py`（內容即 `schema.sql`）。

既有的資料庫升級，請依序執行：

1. 備份資料庫。
2. 部署新版 Kafka 服務（見 `kafka/README.md`）與新版後端。
3. 套用 `migrations/001_hardening.sql`（方向統一大寫、email 不可重複）。
4. 把明文密碼轉成雜湊。第一行只顯示筆數，第二行才會寫入：

```bash
docker compose run --rm app ./hash-passwords
docker compose run --rm app ./hash-passwords -apply
```

沒有執行第 4 步，員工登入時也會各自自動轉換，但沒登入過的人仍是明文。轉換後無法回到舊版後端。

### 2.7.1. 測試

```bash
go test ./...
```

整合測試需要一個**可以清空**的 Postgres，設定以下變數才會執行：

```bash
docker run -d --rm --name hr-test-pg -e POSTGRES_PASSWORD=test -p 127.0.0.1:55999:5432 postgres:16
TEST_DB_PORT=55999 TEST_DB_USER=postgres TEST_DB_PASSWORD=test TEST_DB_NAME=postgres go test ./...
docker stop hr-test-pg
```

### 2.8. 停止容器

```bash
docker-compose down
```

### 2.9. 查看日誌

```bash
docker-compose logs -f
```

這將顯示即時的運行紀錄，便於 debug。

