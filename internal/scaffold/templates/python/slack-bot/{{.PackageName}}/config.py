import os

from dotenv import load_dotenv

load_dotenv()  # reads .env; variables already set win

NORNS_URL = os.environ.get("NORNS_URL", "http://localhost:4000")
NORNS_API_KEY = os.environ.get("NORNS_API_KEY", "")
ANTHROPIC_API_KEY = os.environ.get("ANTHROPIC_API_KEY", "")
SLACK_BOT_TOKEN = os.environ.get("SLACK_BOT_TOKEN", "")
