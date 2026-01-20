from typing import Iterable, Tuple

import psycopg

TelemetryRow = Tuple[str, str, float, str]


def get_connection(dsn: str) -> psycopg.Connection:
    return psycopg.connect(dsn)


def insert_telemetry(conn: psycopg.Connection, rows: Iterable[TelemetryRow]) -> None:
    with conn.cursor() as cur:
        cur.executemany(
            """
            INSERT INTO telemetry (well_id, sensor, value, ts)
            VALUES (%s, %s, %s, %s)
            """,
            rows,
        )
    conn.commit()
