
# HR IN-and-OUT System

本專案為國立臺灣大學《雲原生應用程式開發》課程之期末專案，旨在開發一套**高效能、可監控的打卡系統**，支援短時間內高並發的打卡需求，並提供完整的出缺勤查詢與匯出功能。

## 專案目標

- 支援高併發、大量打卡請求處理。
- 員工可查詢每日出勤與歷史紀錄。
- 主管可查詢團隊資料並匯出出勤報告。
- 系統可即時監控打卡請求處理狀況與效能瓶頸。

## 技術架構與工具

| 技術               | 說明                                                         |
|--------------------|--------------------------------------------------------------|
| Kafka              | 處理非同步打卡請求，確保系統穩定與擴展性。                   |
| Docker & Compose   | 容器化所有元件，確保部署一致性。                             |
| GCP VM             | 作為部署環境，模擬企業場景中單節點應用部署。                 |
| Prometheus & Grafana | 監控 Kafka 處理量與系統運行狀況。                          |
| RESTful API        | 提供前後端通訊介面。                                          |


---

## 主要功能

### 員工功能

- 查詢個人歷史打卡紀錄。
- 檢視每日出缺勤情況與工時。

### 主管功能

- 查詢部門員工的打卡資料與加班統計。
- 匯出部門出勤紀錄為 **CSV / PDF**。
- 管理下屬員工出勤紀錄，輔助人資決策。

---

## 系統效能與壓力測試

- 模擬腳本成功達成 **5,293 requests/second (RPS)** 的打卡請求處理。
- Kafka 消費流暢無延遲堆積，VM 單節點可穩定支撐高流量測試。
- 系統所有元件皆可視覺化監控（包含 Kafka TPS、CPU 使用率等）。

---

## 安裝與啟動

### 前置需求

請先安裝以下工具以啟動本系統：

* [Docker](https://www.docker.com/)（建議版本 20.10+）
* `docker-compose`（或使用新版 Docker CLI 的 `docker compose`）

### 系統架構簡介

| 模組         | 技術架構                  |
| ---------- | --------------------- |
| 前端         | Vue.js                |
| 後端         | Go (Golang)           |
| 資料庫         | PostgreSQL           |
| Kafka 訊息佇列 | Bitnami Kafka |
| 監控系統       | Prometheus + Grafana  |
| 部署工具       | Docker + Compose      |


### Kafka 使用 Bitnami 套件說明

本專案使用 [Bitnami Kafka Docker Image](https://hub.docker.com/r/bitnami/kafka) 來簡化 Kafka 環境建置，整合 Zookeeper 並提供簡潔的環境變數設定方式，支援快速本地部署與跨平台使用。

優點包含：

* 不需額外安裝 JDK
* 易於設定與擴展
* 可搭配 Prometheus exporter 作為監控來源

### 各模組部署與使用說明

請參考子資料夾內的 `README.md`進行套件安裝和布署。

---

當然可以！這一段是用來補充你們的**期末報告簡報**，我會幫你整理得更正式清楚，也讓重點一目了然：

---

## 期末報告簡報連結

📎 **[點我查看簡報內容](https://www.canva.com/design/DAGoE4EaiCs/XC4rmVM4SDvGCrpyzjXnGA/edit?utm_content=DAGoE4EaiCs&utm_campaign=designshare&utm_medium=link2&utm_source=sharebutton)**

### 簡報重點內容：

* **系統整體架構圖**：前後端、Kafka、資料流與部署示意。
* **資料庫設計**：使用關聯式資料庫，設計包含打卡紀錄、員工資料、權限關係等表格。
* **監控與告警服務**：

  * Kafka、後端效能監控（使用 Prometheus + Grafana）
  * 系統資源使用率（如 CPU、Memory、網路 I/O）
* **12-Factor App 實踐**：

  * 環境變數管理
  * 可移植性與開發/部署分離等原則落實
* **Unit Test 單元測試設計**：

  * 後端 API 的 input/output 驗證
* **負載測試結果**：

  * 使用模擬腳本進行打卡壓力測試
  * 達到穩定處理 **5,293 RPS**，Kafka 無積壓

---

## 上線到生產環境

若要將本系統上線到真實企業規模，需要補強的設計（冪等性、Partition Key、資料持久性、認證授權、高可用與可觀測性等）與推進順序，請見 **[PRODUCTION_READINESS.md](PRODUCTION_READINESS.md)**。

---

## 備註

* 本系統為期末專案，並未接入真實硬體打卡機，所有打卡資料為模擬請求產生。
* 可依實際企業需求擴展為多節點架構、引入使用者驗證、通知服務等進階功能。

