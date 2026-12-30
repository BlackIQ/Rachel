# Libs
import uuid  # UUID
from datetime import datetime  # Datetime

# Application
from base.schema import BaseSchema  # Base: Schema
from enums.role import RoleEnum  # Enums: Role


# Create Message
class MessageCreate(BaseSchema):
    content: str


# Read Chat
class MessageRead(MessageCreate):
    id: uuid.UUID

    chat_id: uuid.UUID

    role: RoleEnum

    thinking: str | None = None
    tool_name: str | None = None

    created_at: datetime
    updated_at: datetime
