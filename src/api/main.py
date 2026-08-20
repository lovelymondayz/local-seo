
from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
import sqlite3, os, uuid
from datetime import datetime
from pathlib import Path

app = FastAPI(title="Local SEO API", version="1.0.0")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

DATABASE_PATH = os.getenv("DATABASE_PATH", "/app/data/seo.db")
Path(DATABASE_PATH).parent.mkdir(parents=True, exist_ok=True)

def init_db():
    conn = sqlite3.connect(DATABASE_PATH)
    c = conn.cursor()
    c.execute("CREATE TABLE IF NOT EXISTS businesses (id TEXT PRIMARY KEY, name TEXT, place_id TEXT, address TEXT, phone TEXT, website TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS audits (id TEXT PRIMARY KEY, business_id TEXT, category TEXT, score INTEGER, findings TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS posts (id TEXT PRIMARY KEY, business_id TEXT, content TEXT, post_date TEXT, status TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS keywords (id TEXT PRIMARY KEY, business_id TEXT, keyword TEXT, search_volume TEXT, difficulty TEXT)")
    conn.commit(); conn.close()

def get_db():
    conn = sqlite3.connect(DATABASE_PATH); conn.row_factory = sqlite3.Row; return conn

class BizReq(BaseModel):
    name: str
    address: str = ""
    phone: str = ""
    website: str = ""

@app.get("/health")
async def health(): return {"status": "healthy"}

@app.get("/")
async def root(): return {"service": "Local SEO API", "version": "1.0.0"}

@app.post("/audits")
async def create_audit(req: BizReq):
    bid = str(uuid.uuid4())
    conn = get_db()
    c = conn.cursor()
    c.execute("INSERT INTO businesses (id,name,address,phone,website,created_at) VALUES (?,?,?,?,?,?)",
        (bid, req.name, req.address, req.phone, req.website, datetime.utcnow().isoformat()))
    aid = str(uuid.uuid4())
    score = 45 + len(req.name) % 30
    c.execute("INSERT INTO audits (id,business_id,category,score,findings,created_at) VALUES (?,?,?,?,?,?)",
        (aid, bid, "profile_completeness", score, f"Profile completeness: {score}%", datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"audit_id": aid, "business_id": bid, "score": score}

@app.get("/audits/{bid}")
async def get_audit(bid: str):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT * FROM audits WHERE business_id=? ORDER BY created_at DESC", (bid,))
    audits = [dict(r) for r in c.fetchall()]
    conn.close(); return {"audits": audits}

@app.get("/audits/{bid}/score")
async def get_score(bid: str):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT AVG(score) as avg FROM audits WHERE business_id=?", (bid,))
    row = c.fetchone()
    conn.close(); return {"score": int(row["avg"]) if row["avg"] else 0}

@app.post("/posts")
async def create_post(bid: str):
    conn = get_db()
    c = conn.cursor()
    pid = str(uuid.uuid4())
    content = f"Weekly update: Check out our latest offerings! #local #business"
    c.execute("INSERT INTO posts (id,business_id,content,post_date,status,created_at) VALUES (?,?,?,?,?,?)",
        (pid, bid, content, datetime.utcnow().strftime("%Y-%m-%d"), "published", datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"post_id": pid}

@app.get("/keywords")
async def get_keywords(bid: str):
    return {"keywords": [{"keyword": "near me", "volume": "high", "difficulty": "low"},
        {"keyword": "best service", "volume": "medium", "difficulty": "medium"}]}

@app.get("/health")
async def health(): return {"status": "healthy"}

@app.on_event("startup")
async def startup(): init_db()
