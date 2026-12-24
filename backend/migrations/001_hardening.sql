-- 既有資料庫升級用（新資料庫直接用 schema.sql）。可重複執行。
--
-- 執行前：先備份，並先部署新版 Kafka 服務；舊版仍可能寫入小寫的 "in" / "out"，會被下面的 CHECK 擋下。
-- 若 email 有重複，建立唯一索引時會失敗並整批回滾。先用這條查出來處理：
--   SELECT LOWER(email), COUNT(*) FROM employee GROUP BY 1 HAVING COUNT(*) > 1;
BEGIN;

-- 舊資料的方向統一成大寫。無法辨識的值保留原樣，報表會略過。
UPDATE access_log SET direction = UPPER(direction)
WHERE direction <> UPPER(direction) AND UPPER(direction) IN ('IN', 'OUT');

-- NOT VALID：只檢查新寫入的資料，不因歷史壞資料而失敗，也不會長時間鎖表。
ALTER TABLE access_log DROP CONSTRAINT IF EXISTS access_log_direction_check;
ALTER TABLE access_log ADD CONSTRAINT access_log_direction_check
    CHECK (direction IN ('IN', 'OUT')) NOT VALID;

CREATE UNIQUE INDEX IF NOT EXISTS idx_employee_email_unique ON employee (LOWER(email));
DROP INDEX IF EXISTS idx_employee_email;

COMMIT;
