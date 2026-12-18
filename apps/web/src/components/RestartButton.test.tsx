import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach } from "vitest";
import { RestartButton } from "./RestartButton";
import { api } from "../lib/api";

describe("RestartButton", () => {
  const onRestarted = vi.fn();

  beforeEach(() => {
    onRestarted.mockReset();
    vi.restoreAllMocks();
  });

  it("restarts only after confirming", async () => {
    const restart = vi.spyOn(api, "restartCampaign").mockResolvedValue(undefined);
    render(<RestartButton campaignId="camp_1" onRestarted={onRestarted} />);

    fireEvent.click(screen.getByText("Restart adventure"));
    expect(restart).not.toHaveBeenCalled();
    fireEvent.click(screen.getByText("Yes, restart"));

    await waitFor(() => expect(onRestarted).toHaveBeenCalledTimes(1));
    expect(restart).toHaveBeenCalledWith("camp_1");
  });

  it("shows a failure and does not report a restart", async () => {
    vi.spyOn(api, "restartCampaign").mockRejectedValue(new Error("nope"));
    render(<RestartButton campaignId="camp_1" onRestarted={onRestarted} />);

    fireEvent.click(screen.getByText("Restart adventure"));
    fireEvent.click(screen.getByText("Yes, restart"));

    expect(await screen.findByText("nope")).toBeInTheDocument();
    expect(onRestarted).not.toHaveBeenCalled();
  });
});
