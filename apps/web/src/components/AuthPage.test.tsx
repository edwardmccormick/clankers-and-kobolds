import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { describe, it, expect, vi, beforeEach } from "vitest";
import { AuthPage } from "./AuthPage";

describe("AuthPage", () => {
  const onLogin = vi.fn();
  const onRegister = vi.fn();

  beforeEach(() => {
    onLogin.mockReset();
    onRegister.mockReset();
  });

  it("submits login form with email and password", async () => {
    onLogin.mockResolvedValue(undefined);
    render(<AuthPage onLogin={onLogin} onRegister={onRegister} error={null} />);

    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "a@b.com" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "secret123" } });
    fireEvent.click(screen.getByText("Sign In"));

    await waitFor(() => expect(onLogin).toHaveBeenCalledWith("a@b.com", "secret123"));
  });

  it("displays error from parent", () => {
    render(<AuthPage onLogin={onLogin} onRegister={onRegister} error="Invalid credentials" />);
    expect(screen.getByText("Invalid credentials")).toBeInTheDocument();
  });

  it("validates password match on register", async () => {
    render(<AuthPage onLogin={onLogin} onRegister={onRegister} error={null} />);

    fireEvent.click(screen.getByText("Register"));

    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "a@b.com" } });
    fireEvent.change(screen.getByLabelText("Display Name"), { target: { value: "Alice" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "password1" } });
    fireEvent.change(screen.getByLabelText("Confirm Password"), { target: { value: "password2" } });
    fireEvent.click(screen.getByText("Create Account"));

    await waitFor(() => expect(screen.getByText("Passwords do not match")).toBeInTheDocument());
    expect(onRegister).not.toHaveBeenCalled();
  });

  it("calls guest login when 'Continue as guest' clicked", async () => {
    onLogin.mockResolvedValue(undefined);
    render(<AuthPage onLogin={onLogin} onRegister={onRegister} error={null} />);

    fireEvent.click(screen.getByText("Continue as guest"));

    await waitFor(() => expect(onLogin).toHaveBeenCalledWith("", ""));
  });

  it("submits register form with all fields", async () => {
    onRegister.mockResolvedValue(undefined);
    render(<AuthPage onLogin={onLogin} onRegister={onRegister} error={null} />);

    fireEvent.click(screen.getByText("Register"));

    fireEvent.change(screen.getByLabelText("Email"), { target: { value: "a@b.com" } });
    fireEvent.change(screen.getByLabelText("Display Name"), { target: { value: "Alice" } });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "password123" } });
    fireEvent.change(screen.getByLabelText("Confirm Password"), { target: { value: "password123" } });
    fireEvent.click(screen.getByText("Create Account"));

    await waitFor(() => expect(onRegister).toHaveBeenCalledWith("a@b.com", "Alice", "password123"));
  });
});
