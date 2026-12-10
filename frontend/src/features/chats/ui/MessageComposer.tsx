import { useState, type FormEvent, type KeyboardEvent } from "react";
import { getApiErrorMessage } from "../../../shared/api/client";
import { Icon } from "../../../shared/ui/Icon";

interface MessageComposerProps {
  sending: boolean;
  onSend: (body: string) => Promise<void>;
}

export function MessageComposer({ sending, onSend }: MessageComposerProps) {
  const [body, setBody] = useState("");
  const [error, setError] = useState("");

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = body.trim();
    if (!text || sending) return;

    setError("");
    try {
      await onSend(text);
      setBody("");
    } catch (sendFailure) {
      setError(getApiErrorMessage(sendFailure));
    }
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      event.currentTarget.form?.requestSubmit();
    }
  }

  return (
    <div className="composer-wrap">
      {error && (
        <p className="composer-error" role="alert">
          {error}
        </p>
      )}
      <form className="composer" onSubmit={submit}>
        <textarea
          aria-label="Текст сообщения"
          value={body}
          onChange={(event) => setBody(event.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="Напишите сообщение…"
          maxLength={10000}
          rows={1}
        />
        <div className="composer__footer">
          <span>Enter — отправить · Shift + Enter — новая строка</span>
          <button
            className="send-button"
            type="submit"
            disabled={!body.trim() || sending}
            aria-label="Отправить сообщение"
          >
            {sending ? <span className="button-spinner" /> : <Icon name="send" size={17} />}
          </button>
        </div>
      </form>
      <p className="composer-note">Будьте добры друг к другу — так учиться приятнее</p>
    </div>
  );
}
