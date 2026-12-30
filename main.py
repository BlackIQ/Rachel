# Libs
from fastapi import FastAPI  # FastAPI
from fastapi.middleware.cors import CORSMiddleware  # FastAPI CORS

# Application
from routers import application, chat, message  # Routers

app = FastAPI(
    title="Rachel Agent",
    version="0.1.0",
    summary="Backend of Rachel Agent (Assistant)",
    description="Bringing my old Rachel back alive! Rachel is an Agent to communicate with my home hardware things!",
    openapi_tags=[
        {"name": "Application", "description": "Application endpoints"},
        {"name": "Chat", "description": "Chat endpoints"},
        {"name": "Message", "description": "Message endpoints"},
    ],
    contact={
        "name": "Amirhossein Mohammadi",
        "url": "https://amirhossein.info",
        "email": "hi@amirhossein.info",
    },
)

app.add_middleware(
    CORSMiddleware,
    allow_credentials=True,
    allow_origins=[
        "http://127.0.0.1:8000",
        "http://127.0.0.1:5173",
    ],
    allow_methods=["GET", "POST", "PATCH", "DELETE", "OPTIONS"],
    allow_headers=["*"],
)

# Frontend
# app.frontend("/", directory="frontend/dist")

# Include routers
app.include_router(application.router, prefix="")
app.include_router(chat.router, prefix="/api")
app.include_router(message.router, prefix="/api")
