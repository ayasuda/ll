"""
batch/main.py — 返却期限超過者の抽出とログ出力（雛形）

session01: 起動確認できる最小実装。
メール送信はログ出力で代替。
"""
import logging
import os
import time
from datetime import date

import psycopg2

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(message)s",
)
logger = logging.getLogger(__name__)


def get_db_connection():
    return psycopg2.connect(
        host=os.environ.get("DB_HOST", "localhost"),
        port=os.environ.get("DB_PORT", "5432"),
        dbname=os.environ.get("DB_NAME", "lldb"),
        user=os.environ.get("DB_USER", "lluser"),
        password=os.environ.get("DB_PASSWORD", "llpassword"),
    )


def find_overdue_loans(conn):
    today = date.today()
    with conn.cursor() as cur:
        cur.execute(
            """
            SELECT l.id, l.user_id, l.book_id, l.due_date
            FROM loans l
            WHERE l.due_date < %s AND l.returned_at IS NULL
            """,
            (today,),
        )
        return cur.fetchall()


def run():
    logger.info("Batch started")
    try:
        conn = get_db_connection()
        overdue = find_overdue_loans(conn)
        if overdue:
            logger.info("Found %d overdue loan(s)", len(overdue))
            for loan in overdue:
                logger.info(
                    "[REMIND] loan_id=%s user_id=%s book_id=%s due_date=%s",
                    *loan,
                )
        else:
            logger.info("No overdue loans")
        conn.close()
    except Exception as e:
        logger.error("Batch error: %s", e)
    logger.info("Batch finished")


if __name__ == "__main__":
    run()
    # コンテナを起動状態に保つ（本番ではスケジューラーに置き換える）
    logger.info("Idling. Replace with scheduler (cron/k8s CronJob) in production.")
    while True:
        time.sleep(3600)
