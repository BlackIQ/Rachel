# Libs
from sqlalchemy import create_engine  # SQLAlchemy
from sqlalchemy.orm import sessionmaker  # SQLAlchemy ORM

# Application
from core.settings import settings  # Core: Settings

# DB Engine
engine = create_engine(
    settings.DATABASE_PATH,
    connect_args={"check_same_thread": False},
)

# Session
SessionLocal = sessionmaker(
    bind=engine,
    autoflush=False,
    autocommit=False,
)
