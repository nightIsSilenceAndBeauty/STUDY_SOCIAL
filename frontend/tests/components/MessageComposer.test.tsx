import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ApiError } from "../../src/shared/api/client";
import { MessageComposer } from "../../src/features/chats/ui/MessageComposer";

describe("MessageComposer", () => {
  it("sends trimmed text and clears the draft after success", async () => {
    const user = userEvent.setup();
    const onSend = vi.fn().mockResolvedValue(undefined);
    render(<MessageComposer sending={false} onSend={onSend} />);

    await user.type(screen.getByRole("textbox", { name: "Текст сообщения" }), "  Привет!  ");
    await user.click(screen.getByRole("button", { name: "Отправить сообщение" }));

    expect(onSend).toHaveBeenCalledOnce();
    expect(onSend).toHaveBeenCalledWith("Привет!");
    expect(screen.getByRole("textbox", { name: "Текст сообщения" })).toHaveValue("");
  });

  it("submits on Enter and preserves a line break on Shift+Enter", async () => {
    const user = userEvent.setup();
    const onSend = vi.fn().mockResolvedValue(undefined);
    render(<MessageComposer sending={false} onSend={onSend} />);
    const input = screen.getByRole("textbox", { name: "Текст сообщения" });

    await user.type(input, "Первая строка");
    await user.keyboard("{Shift>}{Enter}{/Shift}");
    expect((input as HTMLTextAreaElement).value).toContain("Первая строка");
    expect(onSend).not.toHaveBeenCalled();

    await user.keyboard("{Enter}");
    expect(onSend).toHaveBeenCalledWith("Первая строка");
  });

  it("does not submit blank text and disables sending while a request is pending", async () => {
    const user = userEvent.setup();
    const onSend = vi.fn().mockResolvedValue(undefined);
    const { rerender } = render(<MessageComposer sending={false} onSend={onSend} />);
    const input = screen.getByRole("textbox", { name: "Текст сообщения" });
    const button = screen.getByRole("button", { name: "Отправить сообщение" });

    expect(button).toBeDisabled();
    await user.type(input, "   ");
    expect(button).toBeDisabled();

    rerender(<MessageComposer sending={true} onSend={onSend} />);
    expect(button).toBeDisabled();
    expect(onSend).not.toHaveBeenCalled();
  });

  it("keeps the draft and shows a safe message if sending fails", async () => {
    const user = userEvent.setup();
    const onSend = vi.fn().mockRejectedValue(new ApiError(403, "forbidden", "private details"));
    render(<MessageComposer sending={false} onSend={onSend} />);
    const input = screen.getByRole("textbox", { name: "Текст сообщения" });

    await user.type(input, "Не теряй этот текст");
    await user.click(screen.getByRole("button", { name: "Отправить сообщение" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "У вас нет доступа к этому действию",
    );
    expect(input).toHaveValue("Не теряй этот текст");
  });
});
