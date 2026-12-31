// React
import { useState } from "react";

// MUI
import { Box, Collapse, Typography } from "@mui/material";

// MUI Icons
import CheckCircleOutlineRounded from "@mui/icons-material/CheckCircleOutlineRounded";
import ErrorOutlineRounded from "@mui/icons-material/ErrorOutlineRounded";
import ExpandMoreRounded from "@mui/icons-material/ExpandMoreRounded";

// Lib
import type { Message } from "../types/message";

function formatToolContent(content: string): string {
  try {
    const parsed = JSON.parse(content) as {
      success?: boolean;
      message?: string;
      data?: unknown;
      error?: string;
    };

    if (parsed.message) return parsed.message;
    if (parsed.success === false && parsed.error) return String(parsed.error);
    if (parsed.data && typeof parsed.data === "object") {
      const data = parsed.data as Record<string, unknown>;
      if ("temperature" in data || "humidity" in data) {
        const parts: string[] = [];
        if (data.temperature != null) parts.push(`${data.temperature}°C`);
        if (data.humidity != null) parts.push(`${data.humidity}% humidity`);
        return parts.join(" · ");
      }
    }

    return content;
  } catch {
    return content;
  }
}

function friendlyToolName(name: string | null): string {
  if (!name) return "tool";
  return name
    .replace(/^get_/, "")
    .replace(/^turn_/, "")
    .replace(/_/g, " ");
}

type Props = {
  tools: Message[];
};

export default function ToolGroup({ tools }: Props) {
  const [open, setOpen] = useState(false);
  const hasError = tools.some((tool) => tool.tool_error === true);

  const summary =
    tools.length === 1
      ? formatToolContent(tools[0].content)
      : `${tools.length} actions`;

  return (
    <Box sx={{ display: "flex", justifyContent: "flex-start" }}>
      <Box sx={{ maxWidth: { xs: "95%", sm: "80%" } }}>
        <Box
          component="button"
          type="button"
          onClick={() => setOpen((v) => !v)}
          aria-label={hasError ? "Tool calls failed" : "Tool calls succeeded"}
          sx={{
            all: "unset",
            cursor: "pointer",
            display: "inline-flex",
            alignItems: "center",
            gap: 0.6,
            px: 0.75,
            py: 0.35,
            borderRadius: 1,
            color: hasError ? "error.main" : "text.secondary",
            transition: "color 120ms ease, background-color 120ms ease",
            "&:hover": {
              color: "text.primary",
              bgcolor: "action.hover",
            },
          }}
        >
          {hasError ? (
            <ErrorOutlineRounded
              role="img"
              titleAccess="Tool failed"
              data-testid="tool-error-icon"
              sx={{ fontSize: 15, flexShrink: 0 }}
            />
          ) : (
            <CheckCircleOutlineRounded
              role="img"
              titleAccess="Tool succeeded"
              data-testid="tool-success-icon"
              sx={{ fontSize: 15, flexShrink: 0, color: "success.main" }}
            />
          )}
          <Typography
            component="span"
            sx={{
              fontSize: "0.75rem",
              lineHeight: 1.4,
              fontWeight: 500,
            }}
          >
            {summary}
          </Typography>
          <ExpandMoreRounded
            sx={{
              fontSize: 16,
              opacity: 0.7,
              transform: open ? "rotate(180deg)" : "none",
              transition: "transform 150ms ease",
            }}
          />
        </Box>

        <Collapse in={open}>
          <Box
            sx={{
              mt: 0.75,
              ml: 0.5,
              pl: 1.25,
              borderLeft: "2px solid",
              borderColor: "divider",
              display: "flex",
              flexDirection: "column",
              gap: 0.5,
            }}
          >
            {tools.map((t) => (
              <Typography
                key={t.id}
                variant="caption"
                color="text.secondary"
                sx={{
                  fontSize: "0.75rem",
                  lineHeight: 1.45,
                  overflowWrap: "anywhere",
                }}
              >
                <Box
                  component="span"
                  sx={{
                    display: "inline-flex",
                    alignItems: "baseline",
                    gap: 0.5,
                  }}
                >
                  {t.tool_error ? (
                    <ErrorOutlineRounded
                      role="img"
                      titleAccess="Tool failed"
                      sx={{ fontSize: 14, color: "error.main", flexShrink: 0 }}
                    />
                  ) : (
                    <CheckCircleOutlineRounded
                      role="img"
                      titleAccess="Tool succeeded"
                      sx={{
                        fontSize: 14,
                        color: "success.main",
                        flexShrink: 0,
                      }}
                    />
                  )}
                  <Box
                    component="span"
                    sx={{ fontWeight: 600, color: "text.primary" }}
                  >
                    {friendlyToolName(t.tool_name)}
                  </Box>
                </Box>{" "}
                {formatToolContent(t.content)}
              </Typography>
            ))}
          </Box>
        </Collapse>
      </Box>
    </Box>
  );
}
