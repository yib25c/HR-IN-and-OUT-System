-- 要使用 UUID，先確保安裝 uuid-ossp extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 建立 Organization 表格 (Organization_id 為 INT)
CREATE TABLE IF NOT EXISTS Organization (
    Organization_id VARCHAR(255) PRIMARY KEY,
    Name VARCHAR(255) NOT NULL
);

-- 建立 Employee 表格 (Employee_id 為 UUID)
CREATE TABLE IF NOT EXISTS Employee (
    Employee_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    First_name VARCHAR(255) NOT NULL,
    Last_name VARCHAR(255) NOT NULL,
    Is_manager BOOLEAN DEFAULT FALSE,
    Password VARCHAR(255) NOT NULL, -- bcrypt 雜湊，不可存明文
    Email VARCHAR(255) Not NULL,
    Organization_id VARCHAR(255),
    FOREIGN KEY (Organization_id) REFERENCES Organization(Organization_id)
);

-- 建立 Access_log 表格 (Employee_id 為 UUID)
CREATE TABLE IF NOT EXISTS Access_log (
    Access_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    Employee_id UUID,
    Access_time TIMESTAMP NOT NULL, -- 公司所在地（Asia/Taipei）的當地時間
    Direction VARCHAR(50) CONSTRAINT access_log_direction_check CHECK (Direction IN ('IN', 'OUT')),
    Gate_type VARCHAR(50),
    Gate_name VARCHAR(100),
    Access_result VARCHAR(50),
    FOREIGN KEY (Employee_id) REFERENCES Employee(Employee_id)
);

-- 索引：對應後端實際的查詢條件
-- 個人 / 團隊出勤報表：WHERE employee_id = ? AND access_time BETWEEN ? AND ? ORDER BY access_time
CREATE INDEX IF NOT EXISTS idx_access_log_employee_time ON Access_log (Employee_id, Access_time);
-- 依時間區間掃描（日報、匯出）
CREATE INDEX IF NOT EXISTS idx_access_log_time ON Access_log (Access_time);
-- 登入：WHERE LOWER(email) = LOWER(?)；同時保證 email 不重複
CREATE UNIQUE INDEX IF NOT EXISTS idx_employee_email_unique ON Employee (LOWER(Email));
-- 部門成員：WHERE organization_id = ? / LIKE 'prefix%'（varchar_pattern_ops 讓前綴 LIKE 也能用索引）
CREATE INDEX IF NOT EXISTS idx_employee_org ON Employee (Organization_id varchar_pattern_ops);
