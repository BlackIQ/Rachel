# Libs
from pydantic_settings import BaseSettings  # Pydantic Settings


# Settings
class Settings(BaseSettings):
    # Ollama
    MODEL: str = ""
    STREAM: bool = False
    THINK: bool = False

    # Database
    DATABASE_PATH: str = ""


# Run the settings
settings = Settings()
