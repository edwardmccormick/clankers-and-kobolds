import { render, screen, fireEvent } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ChatPanel } from "./ChatPanel";
import { api } from "../lib/api";

afterEach(() => vi.restoreAllMocks());

it("catches up and keeps the input when the scene is out of date", async () => {
  const getMessages = vi.spyOn(api, "getMessages").mockResolvedValue([]);
  vi.spyOn(api, "submitTurn").mockRejectedValue(new Error("API error: 409 — your character is no longer in that scene"));
  const refresh = vi.fn();
  render(<ChatPanel campaignId="c" characterId="p" sceneId="crypt" onTurnSubmitted={refresh} />);

  const say = screen.getAllByRole("textbox")[0] as HTMLInputElement;
  fireEvent.change(say, { target: { value: "Hello" } });
  fireEvent.keyDown(say, { key: "Enter" });

  expect(await screen.findByRole("status")).toHaveTextContent("nothing happened");
  expect(refresh).toHaveBeenCalledOnce();
  expect(getMessages).toHaveBeenCalledTimes(2);
  expect(say.value).toBe("Hello");
});
