# Libs
import uuid  # UUID

from sqlalchemy import Uuid, String, Text, ForeignKey  # SQLAlchemy
from sqlalchemy.orm import Mapped, mapped_column, relationship  # SQLAlchemy ORM

# Application
from base.model import BaseModel  # Base: Model
from enums.role import RoleEnum  # Enums: Role


# Message Model
class Message(BaseModel):
    __tablename__ = "messages"

    # Columns
    role: Mapped[RoleEnum] = mapped_column(
        String(20),
        nullable=False,
    )
    content: Mapped[str] = mapped_column(
        Text,
        nullable=False,
    )
    thinking: Mapped[str | None] = mapped_column(
        Text,
        nullable=True,
    )
    tool_name: Mapped[str | None] = mapped_column(
        String(100),
        nullable=True,
    )
    tool_error: Mapped[str | None] = mapped_column(
        Text,
        nullable=True,
    )

    # Foreign Keys
    chat_id: Mapped[uuid.UUID] = mapped_column(
        Uuid(as_uuid=True),
        ForeignKey("chats.id", ondelete="CASCADE"),
        index=True,
        nullable=False,
    )

    # Relationships
    chat: Mapped["Chat"] = relationship(
        "Chat",
        back_populates="messages",
    )
