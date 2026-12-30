# Libs
from pydantic_settings import BaseSettings  # Pydantic Settings


# Settings
class Settings(BaseSettings):
    # Ollama
    MODEL: str = "rachel2:e2b"
    STREAM: bool = False
    THINK: bool = False

    # Database
    DATABASE_PATH: str = "sqlite:///./data/rachel.db"


# Run the settings
settings = Settings()
