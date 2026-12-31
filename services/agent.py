# Libs
import json  # Json
from typing import Any, Mapping  # Typing

from fastmcp import Client, ClientGroup  # FastMCP
from fastmcp.client.transports import StreamableHttpTransport  # FastMCP Client
from ollama import chat, ChatResponse, Message, Tool  # Ollama

# Application
from core.settings import settings  # Core: Settings
from enums.role import RoleEnum  # Enums: Role
from models.message import Message as MessageModel  # Models: Message

home_transport = StreamableHttpTransport("http://127.0.0.1:8008/mcp")
home_client = Client(home_transport)

group = ClientGroup({
    "home": home_client,
})


def _serialize_tool_result(result) -> tuple[str, bool]:
    is_error = bool(getattr(result, "is_error", False))

    if getattr(result, "structured_content", None) is not None:
        try:
            content = json.dumps(
                result.structured_content,
                ensure_ascii=False,
                default=str,
            )
            return content, is_error
        except Exception:
            pass

    text_parts = []
    for block in getattr(result, "content", []) or []:
        if hasattr(block, "text") and block.text:
            text_parts.append(block.text)

    if text_parts:
        return "\n".join(text_parts), is_error

    if is_error:
        return (
            json.dumps(
                {"success": False, "error": "tool returned error"},
                ensure_ascii=False,
            ),
            True,
        )

    return json.dumps({"success": True}, ensure_ascii=False), False


def build_ollama_tools(mcp_tools) -> list[Tool]:
    ollama_tools = []

    for tool in mcp_tools:
        schema = getattr(tool, "input_schema", None) or {}

        ollama_tools.append(
            Tool(
                type="function",
                function=Tool.Function(
                    name=tool.name,
                    description=tool.description or "",
                    parameters=schema,
                ),
            ),
        )

    return ollama_tools


def _build_messages(history: list[MessageModel]) -> list[Message]:
    messages: list[Message] = []

    for message in history:
        msg = Message(
            role=message.role,
            content=message.content,
            tool_name=message.tool_name,
            thinking=message.thinking,
        )

        messages.append(msg)

    return messages


async def run_agent(history: list[MessageModel]) -> list[Message]:
    messages = _build_messages(history)

    new_messages: list[Message] = []

    async with group:
        mcp_tools = await group.list_tools()
        ollama_tools = build_ollama_tools(mcp_tools)

        # First call
        response: ChatResponse = chat(
            model=settings.MODEL,
            messages=messages,
            think=settings.THINK,
            tools=ollama_tools,
        )

        assistant_msg = response.message
        messages.append(assistant_msg)

        content = (assistant_msg.content or "").strip()
        thinking = getattr(assistant_msg, "thinking", None) or ""

        if content or thinking:
            new_messages.append(
                Message(
                    content=content,
                    role=RoleEnum.ASSISTANT,
                    thinking=thinking if thinking else None,
                    tool_name=None,
                ),
            )

        tool_calls = assistant_msg.tool_calls or []
        if not tool_calls:
            return new_messages

        for tool_call in tool_calls:
            tool_name = tool_call.function.name
            arguments: Mapping[str, Any] | None = tool_call.function.arguments or {}

            try:
                result = await group.call_tool(tool_name, dict(arguments))
                tool_content, is_error = _serialize_tool_result(result)
            except Exception as exc:
                tool_content = str(exc)
                is_error = True

            messages.append(
                Message(
                    role="tool",
                    tool_name=tool_name,
                    content=(
                        tool_content
                        if not is_error
                        else json.dumps(
                            {"isError": True, "content": tool_content},
                            ensure_ascii=False,
                        )
                    ),
                ),
            )

            new_messages.append(
                Message(
                    content=tool_content,
                    role=RoleEnum.TOOL,
                    tool_name=tool_name,
                    thinking=None,
                ),
            )

        final_response: ChatResponse = chat(
            model=settings.MODEL,
            messages=messages,
            think=settings.THINK,
            tools=ollama_tools,
        )

        final_content = (final_response.message.content or "").strip()
        final_thinking = getattr(final_response.message, "thinking", None) or ""

        new_messages.append(
            Message(
                content=final_content,
                role=RoleEnum.ASSISTANT,
                thinking=final_thinking if final_thinking else None,
                tool_name=None,
            ),
        )

        return new_messages
