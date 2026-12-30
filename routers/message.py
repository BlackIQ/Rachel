# Libs
import uuid  # UUID
from datetime import datetime, timezone  # Datetime

from fastapi import APIRouter, Depends, HTTPException, status  # FastAPI
from sqlalchemy.orm import Session  # SQLAlchemy

# Application
from dependencies.database import get_db  # Dependencies: Database
from enums.role import RoleEnum  # Enums: Role
from models.chat import Chat  # Models: Chat
from models.message import Message  # Models: Message
from schemas.message import MessageRead, MessageCreate  # Schemas: Message
from services.agent import run_agent  # Services: Agent

router = APIRouter(
    prefix="/messages",
    tags=["Message"],
)


@router.get(
    "/{chat_id}",
    response_model=list[MessageRead],
)
async def all_messages(
    chat_id: uuid.UUID,
    db: Session = Depends(get_db),
):
    db_chat = (
        db.query(Chat)
        .where(
            Chat.id == chat_id,
            Chat.deleted_at.is_(None),
        )
        .one_or_none()
    )

    if not db_chat:
        raise HTTPException(
            status_code=404,
            detail="Chat not found",
        )

    db_messages = (
        db.query(Message)
        .where(Message.chat_id == db_chat.id)
        .order_by(Message.created_at.asc())
        .all()
    )

    return db_messages


@router.post(
    "/{chat_id}",
    response_model=MessageRead,
    status_code=status.HTTP_201_CREATED,
)
async def create_message(
    chat_id: uuid.UUID,
    message_data: MessageCreate,
    db: Session = Depends(get_db),
):
    db_chat = (
        db.query(Chat)
        .where(
            Chat.id == chat_id,
            Chat.deleted_at.is_(None),
        )
        .one_or_none()
    )

    if not db_chat:
        raise HTTPException(
            status_code=404,
            detail="Chat not found",
        )

    user_message = Message(
        content=message_data.content,
        role=RoleEnum.USER,
        chat_id=db_chat.id,
    )

    db.add(user_message)
    db.commit()
    db.refresh(user_message)

    db_messages = (
        db.query(Message)
        .where(Message.chat_id == db_chat.id)
        .order_by(Message.created_at.asc())
        .all()
    )

    try:
        new_messages_data = await run_agent(db_messages)
    except Exception as e:
        raise HTTPException(
            status_code=500,
            detail=f"Agent error: {str(e)}",
        )

    last_assistant = None

    for msg_data in new_messages_data:
        db_msg = Message(
            content=msg_data["content"],
            role=msg_data["role"],
            tool_name=msg_data.get("tool_name"),
            tool_error=msg_data.get("tool_error", False),
            thinking=msg_data.get("thinking"),
            chat_id=db_chat.id,
        )

        db.add(db_msg)

        if msg_data["role"] == RoleEnum.ASSISTANT:
            last_assistant = db_msg

    db_chat.updated_at = datetime.now(timezone.utc)

    db.commit()

    if last_assistant:
        db.refresh(last_assistant)

        return last_assistant

    db.refresh(user_message)

    return user_message
