import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import ToolGroup from "./ToolGroup";
import type { Message } from "../types/message";

function toolMessage(
  id: string,
  content: string,
  tool_error: boolean,
): Message {
  return {
    id,
    chat_id: "chat-1",
    content,
    role: "tool",
    tool_name: "get_home_temperature",
    tool_error,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
  };
}

describe("ToolGroup", () => {
  it("shows a failure state and keeps its detail available", () => {
    render(<ToolGroup tools={[toolMessage("1", "sensor offline", true)]} />);

    expect(screen.getByTestId("tool-error-icon")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tool calls failed" }));
    expect(screen.getAllByText("sensor offline")).toHaveLength(2);
  });

  it("shows success for successful persisted results", () => {
    render(
      <ToolGroup
        tools={[toolMessage("1", '{"data":{"temperature":21}}', false)]}
      />,
    );

    expect(screen.getByTestId("tool-success-icon")).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", { name: "Tool calls succeeded" }),
    );
    expect(screen.getAllByText("21°C")).toHaveLength(2);
  });
});
