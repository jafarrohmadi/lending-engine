#!/usr/bin/env python3
import os
import secrets
from pathlib import Path

env_path = Path("/home/ubuntu/lending-engine/prod.env")

db_pw = secrets.token_hex(20)
rmq_pw = secrets.token_hex(16)
jwt_key = secrets.token_hex(32)
# The core refuses to start in production with the well-known demo password (F-12).
demo_pw = secrets.token_urlsafe(18)
rmq_url = "".join(["amqp://", "lending", ":", rmq_pw, "@", "rabbitmq:5672/"])

entries = [
    ("APP_ENV", "production"),
    ("AUTH_REQUIRED", "true"),
    ("DB_USER", "postgres"),
    ("DB_PASSWORD", db_pw),
    ("PGPASSWORD", db_pw),
    ("POSTGRES_PASSWORD", db_pw),
    ("DB_NAME", "crediq"),
    ("DB_SSLMODE", "disable"),
    ("RABBITMQ_USER", "lending"),
    ("RABBITMQ_PASS", rmq_pw),
    ("RABBITMQ_URL", rmq_url),
    ("JWT_SIGNING_KEY", jwt_key),
    ("CORS_ALLOWED_ORIGINS", "https://crediq.id,https://www.crediq.id"),
    ("SEED_DEMO_USERS", "false"),
    ("DEMO_USER_PASS", demo_pw),
]

content = "\n".join(f"{k}={v}" for k, v in entries) + "\n"
env_path.write_text(content, encoding="utf-8")
os.chmod(env_path, 0o600)
print(f"Wrote {len(entries)} variables to {env_path}")
