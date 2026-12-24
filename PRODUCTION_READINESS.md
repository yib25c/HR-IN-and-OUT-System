# 從課程專案到生產環境：HR IN-and-OUT System 上線架構調整

> 本文件以系統架構師的角度，盤點這套打卡系統若要真正上線到 10 萬名員工規模的企業（或類似 LINE TODAY 等級的高併發服務），還缺少哪些設計、為什麼需要、以及具體該怎麼做。
>
> 所有「現況」都對應到 repo 內的實際程式碼（以 `feat/async-kafka-batch-metrics` 分支為準）。

>
> **更新（2026-12-25）**：以下項目已完成，內文的「現況」描述的是修正前的狀態。
>
> - 密碼改用 bcrypt、報表依角色授權、登入限流（2.4）；設備金鑰（2.5，尚未做到 mTLS 或請求簽章）
> - Kafka 確認後才回 202（2.3，仍是單一 broker）；`event_id` 去重與 idempotent producer（2.1，`event_id` 為選填）
> - 輸入驗證、方向統一大寫、時區換算（3.1，欄位仍是 `TIMESTAMP`）；DLQ（3.2，尚無重送工具）
> - 健康檢查不再依賴 `curl`（3.4）

---

## 0. 先校正一個前提：這個系統真正的難點不是吞吐量

先算一下真實流量：

| 假設 | 數值 |
|---|---|
| 員工數 | 100,000 人 |
| 每人每天刷卡 | 約 2～4 次（上班、下班、外出） |
| 尖峰窗口 | 08:00～09:00，大部分人集中在 08:20～08:35 這 15 分鐘 |
| 尖峰平均 | 100,000 ÷ 900 秒 ≈ **110 req/s** |
| 尖峰瞬間（假設 10 倍突波） | 約 **1,000～2,000 req/s** |

壓測做到的 **5,293 req/s 已經是需求的 3～5 倍**。所以要上線，重點不是再把 QPS 往上推，而是下面這三件事：

1. **正確性**：一筆打卡不能少記，也不能多記。重複打卡和漏打卡都會直接影響薪資和勞資爭議。
2. **安全性**：這是含個資和薪資依據的系統，現在有幾個上線前必須修掉的安全漏洞。
3. **可營運性**：出事時要能察覺、定位、復原，而且不用停機。

這也是面試或架構審查時最好先講清楚的觀點：**「我量過需求，知道瓶頸不在吞吐量，所以把設計重心放在資料正確性。」**

---

## 1. 優先順序總覽

| 優先 | 項目 | 解決的問題 | 現況 |
|---|---|---|---|
| **P0** 上線前必做 | 1. 端到端冪等性 | 網路重試、設備重送造成重複打卡 | 只處理了 consumer 重複消費 |
| P0 | 2. Partition Key 與擴展策略 | 同一員工的事件亂序、無法水平擴展 | 沒有 key，partition 數寫死 |
| P0 | 3. 資料持久性（Kafka 叢集 + 回應語意） | 機器掛掉時打卡紀錄遺失 | 單一 broker、回 202 時訊息只在記憶體裡 |
| P0 | 4. 認證與授權 | 密碼外洩、越權查看他人出勤 | 明文密碼、路徑上的 userID 沒驗證 |
| P0 | 5. 設備端認證 | 任何人都能偽造打卡 | `/api/clock` 完全公開 |
| **P1** 上線初期 | 6. 資料模型與時間語意 | 時區錯誤、大小寫不一致導致報表算錯 | `"in"` vs `"IN"`、時間存成無時區字串 |
| P1 | 7. 毒訊息與 DLQ | 壞資料默默消失，無法補救 | 只寫 log |
| P1 | 8. 資料庫高可用、讀寫分離、資料保存 | DB 單點故障、報表拖垮寫入、法規保存年限 | 單一 Postgres、報表即時計算 |
| P1 | 9. 部署平台與自動擴展 | 單台 VM 掛掉整個服務停擺 | 單台 GCP VM + docker-compose |
| P1 | 10. 可觀測性：告警、追蹤、SLO | 出事沒人知道，知道了也查不到原因 | 已有 metrics，沒有告警與追蹤 |
| **P2** 持續改善 | 11. 測試策略 | 改動沒有安全網 | 幾乎沒有測試 |
| P2 | 12. 架構簡化：移除多餘的 HTTP 轉送 | 多一跳延遲、多一個故障點 | 後端用 HTTP 轉給 Kafka 服務 |
| P2 | 13. 個資保護與稽核 | 個資法合規、誰匯出了誰的資料 | 沒有稽核紀錄 |

---

## 2. P0：上線前必做

### 2.1 端到端冪等性（Idempotency）

**要解決的問題**：重複打卡。重複會從三個地方產生，每一層需要不同的防護：

| 重複來源 | 情境 | 現在有沒有防 |
|---|---|---|
| ① 客戶端重試 | 設備送出請求、伺服器已收到，但回應在網路上遺失，設備以為失敗而重送 | ❌ 沒有。重送會變成一則新的 Kafka 訊息 |
| ② Producer 重試 | Producer 送到 broker、broker 已寫入，但 ack 遺失，producer 重送 | ❌ 沒有開啟 idempotent producer |
| ③ Consumer 重複消費 | Consumer 寫完 DB 但還沒提交 offset 就當機，重啟後重讀 | ✅ 已處理：`access_id` 由 topic/partition/offset 算出，搭配 `ON CONFLICT DO NOTHING` |

**關鍵洞察**：目前的 ③ 只能防「同一則 Kafka 訊息被消費兩次」。①、② 產生的是**兩則不同的 Kafka 訊息**（offset 不同），算出來的 `access_id` 也不同，所以 ③ 擋不住。**冪等性必須從源頭建立：ID 要由事件產生的地方決定，而不是由中間的基礎設施決定。**

**做法**：

1. **由打卡設備產生 `event_id`（UUID v7，帶時間排序）**，每次實體刷卡產生一個，重送時沿用同一個。API 以 `Idempotency-Key` header 或 body 欄位接收，缺少就回 400。
2. **API 層快速去重（選配，用來降低下游負擔）**：用 Redis `SET event_id NX EX 86400`。已經存在就直接回 202，不再送進 Kafka。
   - 這一層只是優化，不能當作唯一防線，因為 Redis 可能被清空或故障。
3. **Producer 開啟冪等性**：`enable.idempotence=true`（sarama 為 `config.Producer.Idempotent = true`，需搭配 `Net.MaxOpenRequests = 1`、`RequiredAcks = WaitForAll`），broker 會用 producer ID + sequence number 去掉 ② 的重複。
4. **資料庫是最終防線**：`access_log` 加上 `event_id UUID NOT NULL UNIQUE`，寫入用 `ON CONFLICT (event_id) DO NOTHING`，取代現在由 offset 推導的 `access_id`。
5. **對重複請求回傳相同結果**：重複的請求也回 202，不要回錯誤，否則設備會一直重試。

**另外要區分「業務上的重複」**：員工在 3 秒內刷了兩次卡，這是兩個不同的事件（`event_id` 不同），冪等性不會、也不應該擋掉。這屬於**業務規則**，應該在報表計算時處理（例如同一閘門 60 秒內同方向的刷卡視為一次），而且要保留原始紀錄以供稽核。

### 2.2 Partition Key 與擴展策略

**要解決的問題**：

- **順序性**：之後如果在寫入時就計算狀態（例如「目前在辦公室內」、即時遲到通知），同一個人的 IN/OUT 事件必須依序處理。沒有 key 時，同一人的事件會散在不同 partition，被不同 consumer 以不同速度處理，順序無法保證。
- **水平擴展**：Consumer 的並行度上限等於 partition 數。

**現況**：Producer 沒有設定 key（[producer.go](kafka/internal/messageQueue/producer.go)），partition 數用 broker 預設值 6（[docker-compose.yml](kafka/docker-compose.yml)）。

**做法**：

1. **Key 用 `employee_id`，不要用部門 ID。**

   | Key 選擇 | 分佈 | 順序性 | 評估 |
   |---|---|---|---|
   | 無 key（現況） | 平均 | 無保證 | 無法支援有狀態處理 |
   | **`employee_id`** | **10 萬個 key 經 hash 後非常平均** | **同一員工有序** | ✅ **建議** |
   | 部門 ID | 嚴重不均：大部門（例如 3,000 人的產線）集中在同一個 partition | 同部門有序（通常不需要） | ❌ **會直接造成熱點 partition** |

   熱點 partition 的成因是 **key 的流量分佈不均**，不是 key 的數量。以員工為 key，單一 key 每天只有幾則訊息，不可能成為熱點。以部門為 key，大部門的 partition 在早上 8:30 會塞爆，其他 partition 閒置，加再多 consumer 也沒用。

   尖峰時段所有 partition 的流量**同時**升高，這是時間上的突波，不是 key 分佈的熱點，解法是靠 Kafka 緩衝 + 自動擴展 consumer（見 2.3 和 3.4），不是調整 key。

2. **Partition 數一開始就預留足夠，之後不要改。** 增加 partition 會改變 `hash(key) % N` 的結果，同一個員工的新舊事件會落在不同 partition，切換期間順序就會亂掉。建議依「目標最大 consumer 數」的 2～4 倍來設定，例如 **24 或 48**。Partition 多一點的成本很低，事後要改的成本很高。

3. **Consumer 自動擴展**：以 **consumer lag** 為指標擴展（Kubernetes 上用 KEDA 的 Kafka scaler），而不是 CPU。Consumer 數量上限等於 partition 數，再多的會閒置。

4. **在 consumer 端維持順序**：目前每個 partition 一個 goroutine 依序處理，順序已經保留。未來若要在單一 partition 內再並行處理以提高吞吐量，要改成「依 key 分到固定的 worker」，不能隨機分派。

**誠實的權衡**：以目前「只做 INSERT、報表查詢時才排序」的設計，順序其實不影響正確性（報表依 `access_time` 排序）。Partition key 真正的價值是為**有狀態的即時處理**鋪路。設計文件裡要寫清楚「我們為什麼需要順序」，否則審查者會問。

### 2.3 資料持久性：Kafka 叢集與回應語意

**要解決的問題**：使用者看到「打卡成功」，但紀錄其實沒有被保存。

**現況有兩個漏洞**：

1. **單一 broker，副本數 1**（[docker-compose.yml](kafka/docker-compose.yml)）。`RequiredAcks = WaitForAll` 在只有一個副本時沒有意義，磁碟或 VM 壞掉，資料就沒了。
2. **非同步 producer 在訊息送到 broker 之前就回 202**（[handler.go](kafka/internal/api/handler.go)）。回應之後，訊息還在服務的記憶體 buffer 裡；這時服務被 OOM kill 或機器掛掉，這幾毫秒內的打卡就遺失了，而設備已經收到成功、不會重送。

**做法**：

1. **Kafka 叢集**：至少 3 個 broker 分散在 3 個 zone，`replication.factor=3`、`min.insync.replicas=2`、`unclean.leader.election.enable=false`。建議直接用代管服務（Confluent Cloud、Google Managed Service for Apache Kafka、Amazon MSK），省下維運成本。
2. **回應語意改成「Kafka 確認後才回 202」**：用同步送出，或非同步送出但等待這則訊息的 ack 再回應。Kafka 叢集內的 ack 延遲通常只有個位數毫秒，對打卡體驗沒有影響。
   - 這是**延遲和持久性的取捨**。對打卡系統，「說成功就一定成功」比省 5ms 重要。
   - 搭配 2.1 的冪等性，設備遇到逾時可以安全地重送，形成完整的「至少一次送達 + 冪等寫入 = 實質上剛好一次」。
3. **設備端本地緩衝**：網路斷線時，打卡設備先存在本地，恢復後依序補送（同樣靠 `event_id` 防重複）。這是門禁系統的標準做法，也讓伺服器短暫停機不會漏記。

### 2.4 認證與授權

**要解決的問題**：帳號被盜、資料庫外洩後密碼全部曝光、員工查看他人出勤。

**現況**：

- **密碼明文儲存與比對**：[user_repo.go](backend/internal/repository/user_repo.go) 用 `WHERE password = ?` 比對。資料庫只要外洩一次，所有員工的密碼就全部曝光，而且很多人會在其他服務重複使用同一組密碼。
- **越權存取（IDOR）**：報表 API 的使用者身分來自 URL 路徑，例如 `/report/myRecords/:userID`（[report_routes.go](backend/internal/api/routes/report_routes.go)）。JWT 驗證只確認「有登入」，沒有確認「路徑上的 userID 是不是自己」。任何登入的員工改一下 URL，就能看到任何人的出勤，甚至匯出整個部門的 CSV。
- **資料庫密碼寫在 repo 裡**：[config.yaml](backend/config/config.yaml)。

**做法**：

1. **密碼**：最好直接接企業的 SSO（OIDC / SAML，例如 Google Workspace、Azure AD），系統本身不保存密碼，離職時帳號自動失效。如果一定要自建，改用 `argon2id` 或 `bcrypt` 雜湊，並加上登入失敗次數限制。
2. **授權**：使用者身分**一律從 JWT 取得**（middleware 已經把 `user_id` 放進 context），移除 URL 上的 `:userID`。主管查看部門資料時，伺服器端檢查「這個主管是否管理這個部門」。這是 RBAC（員工 / 主管 / HR / 系統管理員）。
3. **Token**：短效的 access token（15 分鐘）+ refresh token，能撤銷（登出、離職時）。目前 token 有效 72 小時且無法撤銷。
4. **Secrets**：移到 GCP Secret Manager，從 repo 和 git 歷史中移除，並輪換已外洩的密碼。
5. **傳輸**：全站 HTTPS（目前是 HTTP），CORS 從 `*` 改成只允許前端網域。

### 2.5 設備端認證

**要解決的問題**：偽造打卡。目前 `/api/clock` 不需要任何憑證，任何人只要知道某位同事的 `employee_id`，就能替他打卡（代打卡）。

**做法**：

- 每台打卡設備用 **mTLS 用戶端憑證**或**設備專屬的 API key + 請求簽章（HMAC）**來認證，伺服器只接受已註冊設備的請求，並記錄是哪一台設備送的。
- 請求帶時間戳記，拒絕超過時間窗口的請求，防止重放攻擊。
- 若改成手機 App 打卡，則要搭配使用者 JWT + GPS / Wi-Fi 範圍檢查。
- 在 API Gateway 或 Load Balancer 層加上**每台設備的速率限制**。

---

## 3. P1：上線初期

### 3.1 資料模型與時間語意

**要解決的問題**：報表默默算錯，而且很難發現。

**現況**：

- **方向的大小寫不一致**：報表邏輯判斷 `log.Direction == "IN"`（[report.go:35](backend/internal/service/report.go:35)），但壓測腳本送的是 `"in"`（[post.lua](kafka/test/post.lua)）。這些紀錄會被寫入，但在報表裡**永遠不會被算成上班打卡**。
- **時間沒有時區**：`access_time` 欄位是 `TIMESTAMP`（不含時區），API 收字串直接寫入。設備送 `Z`（UTC）時間，報表用台北時間判斷 08:30 遲到，會差 8 小時。
- **遲到規則寫死**：08:30 寫在程式碼裡，無法支援彈性工時、輪班、跨日班。

**做法**：

1. **嚴格的輸入驗證**：`direction` 只接受 `IN` / `OUT` 列舉值，在 API 層就拒絕不合法的值，並在 DB 加上 `CHECK` 約束。
2. **時間欄位改成 `TIMESTAMPTZ`**，一律以 UTC 儲存，只在顯示和計算規則時轉換成員工所在時區。
3. **同時保存兩個時間**：`event_time`（設備刷卡的時間，用來算出勤）和 `received_time`（伺服器收到的時間，用來偵測設備時鐘偏移或補送的延遲事件）。設備要對時（NTP）。
4. **出勤規則資料化**：班別、彈性時間、例外（請假、出差）放在資料表裡，由 HR 設定。

### 3.2 毒訊息與 Dead Letter Queue

**要解決的問題**：壞資料默默消失，事後無法補救。

**現況**：Consumer 遇到格式錯誤或違反外鍵的紀錄，會跳過並寫一行 log（[consumer.go](kafka/internal/messageQueue/consumer.go)）。Log 會輪替清除，資料就永久遺失了。常見情境是新進員工的打卡比 HR 系統建檔還早到，因為外鍵檢查失敗而被丟掉。

**做法**：

- 被拒絕的訊息送進 **DLQ topic**（例如 `checkin-topic.dlq`），保留原始內容、錯誤原因、原始 offset。
- 提供**重新處理的工具**：問題修正後（例如員工資料補建完成），把 DLQ 的訊息重送回主 topic。因為有冪等性，重送是安全的。
- 對 DLQ 的訊息量設告警。
- 對「員工尚未建檔」這類暫時性的資料問題，可以先延遲重試幾次再進 DLQ。

### 3.3 資料庫：高可用、讀寫分離、資料保存

**要解決的問題**：資料庫單點故障、報表查詢拖慢打卡寫入、資料無限增長、法規要求的保存年限。

**現況**：單一 PostgreSQL，沒有副本與備份策略，資料表用 Python 腳本建立，沒有 migration 工具；報表每次查詢都從原始打卡紀錄即時計算。

**做法**：

1. **代管、高可用的資料庫**：Cloud SQL for PostgreSQL 開啟 HA（跨 zone 自動容錯移轉）、自動備份、Point-in-Time Recovery，並**定期演練還原**。沒演練過的備份等於沒有備份。
2. **讀寫分離（CQRS 的精神）**：打卡寫入主庫，報表查詢走唯讀副本。月底主管們同時匯出報表時，不會拖慢早上的打卡寫入。
3. **預先計算彙總表**：由 consumer（或排程）產生 `daily_attendance`（每人每日的上下班時間、工時、遲到）。報表直接查彙總表，不必每次從原始紀錄重算。原始紀錄仍然保留，作為稽核的依據。
4. **依月份分割資料表**：`access_log` 每年約 1 億筆（10 萬人 × 4 次 × 250 天）。依 `event_time` 做月份分割，查詢只掃需要的月份，過期資料可以整個 partition 歸檔或刪除，不需要大量 `DELETE`。
5. **資料保存**：依**勞動基準法第 30 條，出勤紀錄須保存 5 年**。5 年以上的分割可以搬到 Cloud Storage 的冷儲存。
6. **Schema migration 工具**：用 `golang-migrate` 或 `Atlas` 管理 schema 版本，取代手動執行 SQL。
7. **連線池**：Consumer 和 API 擴展到數十個實例時，總連線數會超過 Postgres 的上限，需要 PgBouncer 或 Cloud SQL 的連線池。

### 3.4 部署平台與自動擴展

**要解決的問題**：一台 VM 掛掉，整個服務就停擺；部署時要停機；流量突波時無法自動擴充。

**現況**：所有元件在單一 GCP VM 上用 docker-compose 執行（[GCP_deployment.md](backend/docs/GCP_deployment.md)），API 位址寫死成 IP（[config.yaml](backend/config/config.yaml)）。

**做法**：

1. **無狀態服務上 Kubernetes（GKE）或 Cloud Run**，跨多個 zone，前面放 Load Balancer。
   - API：依 CPU 或 QPS 自動擴展。
   - Consumer：依 consumer lag 自動擴展（KEDA），上限為 partition 數。
2. **有狀態的元件用代管服務**：Kafka、PostgreSQL、Redis 不要自己在 VM 上跑。
3. **健康檢查分成 liveness 與 readiness**：readiness 要檢查 Kafka 與 DB 的連線。目前 compose 的 healthcheck 用 `curl`，但 distroless 映像檔裡沒有 `curl`，所以這個檢查實際上永遠失敗。
4. **CI/CD**：自動測試 → 建置映像檔（用 commit SHA 當 tag，不要用 `latest`）→ 部署到 staging → 漸進式部署到正式環境（rolling 或 canary），可一鍵回滾。
5. **服務位址用 DNS / 服務發現**，不要寫死 IP。
6. **尖峰前預先擴充**：打卡流量非常可預測（每天 08:00、18:00），可以排程在尖峰前先擴充，不必完全依賴被動的自動擴展。

### 3.5 可觀測性：告警、分散式追蹤、SLO

**要解決的問題**：出事時沒人知道；知道了，也查不到一筆打卡卡在哪一段。

**現況**：已經有 Prometheus metrics（QPS、延遲、producer 結果、consumer 批次與拒絕數）與 kafka-exporter，但沒有告警、沒有追蹤、log 是純文字。

**做法**：

1. **定義 SLO**，例如：
   - 打卡 API 可用性 99.95%，p99 延遲 < 200ms。
   - **端到端新鮮度**：99% 的打卡在 30 秒內出現在報表中。
   - **資料完整性**：每日「API 接受的筆數」與「DB 寫入 + DLQ 筆數」對帳一致。
2. **告警**（Alertmanager → Slack / PagerDuty）：consumer lag 持續上升、DLQ 有新訊息、5xx 比例升高、producer 錯誤、DB 寫入重試次數異常。
3. **分散式追蹤**：用 OpenTelemetry，把 trace context 放進 Kafka message header，一筆打卡從設備 → API → Kafka → consumer → DB 可以串成一條完整的 trace。
4. **結構化 log**（JSON），每筆都帶 `event_id`、`employee_id`、`trace_id`，客服接到「我昨天有打卡但系統沒有」時可以直接查到。
5. **Grafana dashboard 用程式碼管理**（provisioning），不要靠手動在 UI 上建立。

---

## 4. P2：持續改善

### 4.1 測試策略

**現況**：除了一個 `messageID` 的單元測試，幾乎沒有自動化測試。現有的壓測（[post.lua](kafka/test/post.lua)）每次都送**同一位員工的同一筆資料**，測不出真實的 key 分佈和 DB 索引效果。

**做法**：

- **單元測試**：報表規則（遲到、工時、跨日班）、輸入驗證。
- **整合測試**：用 Testcontainers 起真的 Kafka 與 Postgres，驗證「重送同一個 `event_id` 只會有一筆」、「consumer 當機重啟後不漏不重」。
- **壓測改用真實分佈**：10 萬個不同的員工 ID、模擬 08:20～08:35 的突波曲線，並同時跑報表查詢，觀察讀寫互相的影響。
- **混沌測試**：壓測過程中砍掉一個 broker、一個 consumer、讓 DB 容錯移轉，驗證**最終筆數完全正確**。這才是這個系統真正要證明的事。

### 4.2 架構簡化：移除多餘的 HTTP 轉送

**現況**：打卡請求的路徑是 前端/設備 → 後端 API →（HTTP）→ Kafka 服務 → Kafka（[clock.go](backend/internal/api/handler/clock.go)）。中間這一跳增加延遲、增加一個故障點，而且兩邊的錯誤語意要對齊。

**做法**：把「接收打卡、寫入 Kafka」做成獨立的 **Ingestion Service**，設備直接呼叫它（經過 API Gateway），後端 API 只負責查詢與管理功能。Consumer 也獨立成自己的部署單位，讓「接收」與「寫入 DB」兩邊可以各自擴展。

```
打卡設備 ──mTLS──► API Gateway ──► Ingestion Service ──► Kafka (RF=3)
                                                          │
                                       Consumer（KEDA 依 lag 擴展）
                                                          │
                                              PostgreSQL 主庫（HA）
                                                          │ 複寫
員工 / 主管 ──SSO──► API Gateway ──► Query API ──► 唯讀副本 + 彙總表
```

### 4.3 個資保護與稽核

**要解決的問題**：出勤紀錄屬於個人資料，受個人資料保護法規範；匯出整個部門的出勤資料是高風險操作。

**做法**：

- **稽核紀錄**：誰在什麼時間查看、匯出了誰的資料，寫入不可修改的稽核日誌。
- **最小權限**：報表只顯示該角色需要的欄位。
- **資料加密**：傳輸中（TLS）與靜態（Cloud SQL 預設加密，敏感欄位可再用應用層加密）。
- **資料保存與刪除政策**：超過保存期限自動刪除，並留下刪除紀錄。

---

## 5. 建議的推進順序

| 階段 | 目標 | 內容 |
|---|---|---|
| **第 1 階段**（約 2～3 週） | 安全且不漏不重 | 2.1 冪等性、2.3 Kafka 叢集與回應語意、2.4 密碼與授權、2.5 設備認證、3.1 輸入驗證與時區 |
| **第 2 階段**（約 2～3 週） | 可以放心交給維運團隊 | 3.2 DLQ、3.3 Cloud SQL HA 與備份還原演練、3.4 GKE + CI/CD、3.5 告警與 SLO |
| **第 3 階段**（持續） | 規模與效率 | 2.2 partition 數調整與 KEDA、3.3 彙總表與資料分割、4.1 混沌測試、4.2 架構拆分、4.3 稽核 |

**為什麼冪等性和持久性排在擴展之前**：目前的效能已經是需求的數倍，但正確性的問題（重複、遺失、越權）只要上線就會發生，而且一旦發生在薪資資料上，修正的成本（人工對帳、勞資爭議）遠高於技術成本。

---

## 6. 一句話總結

> 這個專案證明了「用 Kafka 削峰填谷，可以撐住 5,000+ req/s 的打卡突波」。要上線到真實企業，下一步不是更快，而是**更正確、更安全、更好維運**：從設備端建立冪等 ID、讓「回應成功」等於「資料已持久化」、用 `employee_id` 作為 partition key 兼顧順序與平均分佈，再補上身分授權、高可用與可觀測性，讓系統在任何一個元件故障時，**每一筆打卡都不多也不少**。
