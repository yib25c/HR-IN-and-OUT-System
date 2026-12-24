# 🧭 NativeCloud_HR Monitoring & Kafka Stack

本專案建置一組以 Kafka 為核心、結合 Prometheus 與 Grafana 監控的容器化系統。適合用於開發與測試以 Kafka 為訊息中介的應用程式，並可即時觀察 Kafka Lag 及系統健康狀態。

---

## 📦 使用的服務

| Service         | Image                                 | 作用說明                                                                 |
|----------------|----------------------------------------|--------------------------------------------------------------------------|
| `kafka`         | `apache/kafka:3.9.1`                  | Kafka Broker，提供訊息佇列服務。                                         |
| `app`           | 自行構建 Dockerfile                    | 你的應用程式，會發送或接收 Kafka 訊息。                                   |
| `kafka-exporter`| `danielqsj/kafka-exporter:latest`     | 將 Kafka Lag 指標轉換為 Prometheus 能理解的格式。                        |
| `prometheus`    | `prom/prometheus`                     | 監控系統，定期拉取 exporter 的 metrics。                                 |
| `grafana`       | `grafana/grafana`                     | 圖表化工具，可視化 Kafka metrics 與其他系統狀態。                         |

---

## 🧵 Kafka 預設設定與運作方式

使用的是 Apache Kafka 3.9 單節點架構，主要設定如下：

| 參數                        | 預設值說明                              |
|-----------------------------|------------------------------------------|
| Partition 預設數量          | **6**（預設主題建立時）                  |
| Replication Factor          | **1**（因為是單節點，無副本）             |
| Listener 設定               | `INTERNAL://kafka:9092` 使用 PLAINTEXT 傳輸 |
| Broker ID                   | `1`                                     |
| Inter-Broker 通訊           | 使用 `INTERNAL` listener                 |
| Controller/Broker 整合     | Kafka 同時作為 Controller 與 Broker     |

📌 訊息流程：

1. `app` 發送訊息至 Kafka topic。
2. Kafka 存儲訊息（預設 6 個 partition）。
3. 消費者接收訊息，若沒有及時消費，則會在 Kafka Exporter 中觀察到 lag。

---

## 📊 Grafana 操作指南

1. 啟動服務後，先建立 SSH tunnel（`ssh -L 3000:localhost:3000 <VM>`），瀏覽器再前往 <http://localhost:3000>
2. 帳號為 `admin`，密碼為 `kafka/.env` 的 `GRAFANA_ADMIN_PASSWORD`。
   - 這個變數只在第一次建立 Grafana 資料時生效。舊的安裝請執行 `docker compose exec grafana grafana cli admin reset-admin-password <新密碼>`
3. 登入後，點選左側側邊欄 → "Data Sources" → 選擇或新增 Prometheus（URL: `http://prometheus:9090`）
4. 匯入 Kafka Lag Dashboard：
   - 點選 "+" → "Import"
   - 可使用 dashboard id：`7589`（Kafka Exporter Overview）或匯入自訂 JSON。

---

## 🔧 如何操作與測試 Kafka

### 進入 Kafka container：

```bash
docker exec -it kafka bash
cd /opt/kafka/bin
```

### 建立 Topic：

```bash
./kafka-topics.sh --create --topic my-topic --bootstrap-server kafka:9092 --partitions 3 --replication-factor 1
```

### 檢視 Topic：

```bash
./kafka-topics.sh --list --bootstrap-server kafka:9092
```

### 發送訊息：

```bash
./kafka-console-producer.sh --bootstrap-server kafka:9092 --topic my-topic
```

### 接收訊息：

```bash
./kafka-console-consumer.sh --bootstrap-server kafka:9092 --topic my-topic --from-beginning
```

---

## 🔍 查看 Metrics（Kafka Exporter）

Kafka Exporter 監聽在 `kafka-exporter:9308/metrics`（只在 docker network 內），包含以下重要指標：

| 指標名稱                                   | 說明                         |
| -------------------------------------- | -------------------------- |
| `kafka_consumergroup_lag`              | 消費者群組與 partition 的 lag 數量  |
| `kafka_topic_partition_current_offset` | 每個 partition 當前 offset     |
| `kafka_topic_partition_leader`         | partition leader 所在 broker |

---

## 🔁 啟動與重建服務

### 第一次啟動前：設定金鑰

```bash
cp .env.example .env                 # GRAFANA_ADMIN_PASSWORD
cp config/.env.example config/.env   # 資料庫連線與 DEVICE_API_KEYS
```

`DEVICE_API_KEYS` 沒有設定時服務會拒絕啟動。打卡設備要在 `X-Device-Key` header 帶上自己的金鑰。

### 從 bitnami 版本升級

新的 broker 使用新的 volume（`kafka_logs`），**不會讀到舊 volume 裡的訊息**。升級前請：

1. 先停止打卡設備送出請求（或讓設備暫存）。
2. 在 Grafana 或 kafka-exporter 確認 `kafka_consumergroup_lag` 為 0，代表舊訊息都已寫入資料庫。
3. 再切換到新版。舊的 `kafka_data` volume 會保留，確認無誤後再自行刪除。

### 無法寫入的打卡：DLQ

格式錯誤或員工不存在的紀錄會移到 `checkin-topic.dlq`，保留原始內容，原因在 `reason` header：

```bash
docker exec kafka /opt/kafka/bin/kafka-console-consumer.sh --bootstrap-server kafka:9092 \
  --topic checkin-topic.dlq --from-beginning --property print.headers=true
```

### 啟動：

```bash
docker compose up --build
```

### 關閉：

```bash
docker compose down
```

### 若 port 被占用，可嘗試查看與釋放：https://chatgpt.com/c/67d52a6f-d32c-800b-a15a-57316c11441a

```bash
sudo lsof -i :8080
docker rm -f <container_id>
```

---

## 🕸️ Container 網路互動關係圖

```
[GRAFANA] --> [PROMETHEUS] <-- [KAFKA-EXPORTER] <-- [KAFKA] <-- [APP]
                                  
```

* `kafka-exporter` 定期從 Kafka 拉 Lag 資訊。
* `prometheus` 拉取 `kafka-exporter` 和 `app` 的 metrics。
* `grafana` 從 `prometheus` 可視化全部 metrics。
* `app` 寫入 Kafka。
