import { describe, expect, it } from "vitest";

import { EventParser } from "./sse";

describe("EventParser", () => {
  it("joins events that arrive in arbitrary chunks", () => {
    const parser = new EventParser();
    expect(parser.push("id: 7\nevent: queue.cha")).toEqual([]);
    expect(parser.push('nged\ndata: {"scopeVersion":7}\n')).toEqual([]);
    expect(parser.push("\nid: 8\ndata: a\ndata: b\n\n")).toEqual([
      { id: "7", event: "queue.changed", data: '{"scopeVersion":7}' },
      { id: "8", event: "message", data: "a\nb" },
    ]);
  });

  it("ignores heartbeats and events without data", () => {
    const parser = new EventParser();
    expect(parser.push(": keep-alive\n\nevent: empty\n\ndata: x\n\n")).toEqual([{ id: null, event: "message", data: "x" }]);
  });

  it("accepts CRLF even when a chunk ends between the two characters", () => {
    const parser = new EventParser();
    expect([...parser.push("data: x\r"), ...parser.push("\n\r\n")]).toEqual([{ id: null, event: "message", data: "x" }]);
  });
});
