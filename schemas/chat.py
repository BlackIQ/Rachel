# Libs
import uuid  # UUID
from datetime import datetime  # Datetime

# Application
from base.schema import BaseSchema  # Base: Schema


# Create Chat
class ChatCreate(BaseSchema):
    title: str


# Update Chat
class ChatUpdate(BaseSchema):
    title: str


# Read Chat
class ChatRead(ChatCreate):
    id: uuid.UUID

    created_at: datetime
    updated_at: datetime
