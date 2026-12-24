import psycopg2
from dotenv import load_dotenv
import os

# 載入 .env 檔案
load_dotenv()

# 組合 DB_URL
DB_HOST = os.getenv("DB_HOST")
DB_USER = os.getenv("DB_USER")
DB_PASSWORD = os.getenv("DB_PASSWORD")
DB_NAME = os.getenv("DB_NAME")
DB_PORT = os.getenv("DB_PORT")

DB_URL = f"postgresql://{DB_USER}:{DB_PASSWORD}@{DB_HOST}:{DB_PORT}/{DB_NAME}"

# 結構只維護在 backend/schema.sql 一處
SCHEMA_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "schema.sql")

def create_tables():
    with open(SCHEMA_PATH, encoding="utf-8") as f:
        create_sql = f.read()
    try:
        conn = psycopg2.connect(DB_URL)
        conn.autocommit = True
        cursor = conn.cursor()
        cursor.execute(create_sql)
        print("Tables created successfully.")
        cursor.close()
        conn.close()
    except Exception as e:
        print("Error creating tables:", e)

if __name__ == "__main__":
    create_tables()
