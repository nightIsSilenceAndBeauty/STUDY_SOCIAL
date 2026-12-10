import { useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router";
import { useAuth } from "../../app/use-auth";
import { getApiErrorMessage } from "../../shared/api/client";
import { validateCredentials } from "../../shared/lib/validation";
import { Icon } from "../../shared/ui/Icon";

export function AuthPage() {
  const { signIn, signUp } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [displayName, setDisplayName] = useState("");
  const [nickname, setNickname] = useState("");
  const [password, setPassword] = useState("");
  const [mode, setMode] = useState<"login" | "register">("login");
  const [errors, setErrors] = useState<{
    displayName?: string;
    nickname?: string;
    password?: string;
  }>({});
  const [requestError, setRequestError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const isRegister = mode === "register";

  function toggleMode() {
    setMode((current) => (current === "login" ? "register" : "login"));
    setPassword("");
    setErrors({});
    setRequestError("");
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setRequestError("");
    const validationErrors = validateCredentials(nickname, password, isRegister, displayName);
    setErrors(validationErrors);
    if (Object.keys(validationErrors).length > 0) return;

    setSubmitting(true);
    try {
      if (isRegister) await signUp(nickname, displayName, password);
      else await signIn(nickname, password);
      const returnTo = (location.state as { from?: string } | null)?.from;
      navigate(returnTo ?? "/chats", { replace: true });
    } catch (error) {
      setRequestError(getApiErrorMessage(error));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="auth-layout">
      <section className="auth-story" aria-label="О Study Social">
        <Link className="brand brand--light" to="/" aria-label="Study Social — главная">
          <span className="brand-mark">
            <Icon name="spark" size={19} />
          </span>
          <span>
            study<span className="brand-dot">.</span>social
          </span>
        </Link>
        <div className="story-copy">
          <span className="eyebrow eyebrow--light">УЧЁБА СТАНОВИТСЯ БЛИЖЕ</span>
          <h1>
            Хорошие идеи
            <br />
            рождаются <em>вместе.</em>
          </h1>
          <p>
            Находите своих, объединяйтесь в группы и обсуждайте учёбу в одном спокойном
            пространстве
          </p>
        </div>
        <div className="story-note">
          <div className="story-note__avatars">
            <span>А</span>
            <span>М</span>
            <span>И</span>
            <b>+12</b>
          </div>
          <div>
            <strong>Учиться проще вместе</strong>
            <small>Ваше пространство для общения и идей</small>
          </div>
        </div>
        <span className="story-orbit story-orbit--one" />
        <span className="story-orbit story-orbit--two" />
      </section>

      <section className="auth-panel">
        <div className="auth-panel__top">
          <span>{isRegister ? "Уже с нами?" : "Нет аккаунта?"}</span>
          <button className="auth-switch" type="button" onClick={toggleMode}>
            {isRegister ? "Войти" : "Создать аккаунт"}
          </button>
        </div>
        <div className="auth-form-wrap">
          <span className="eyebrow">
            {isRegister ? "СОЗДАНИЕ АККАУНТА" : "ВХОД В АККАУНТ"}
          </span>
          <h2>{isRegister ? "Присоединяйтесь" : "С возвращением"}</h2>
          <p className="auth-subtitle">
            {isRegister
              ? "Создайте аккаунт и найдите единомышленников"
              : "Войдите, чтобы продолжить общение"}
          </p>

          <form className="auth-form" onSubmit={handleSubmit} noValidate>
            {isRegister && (
              <>
                <label className="field-label" htmlFor="display-name">
                  Имя
                </label>
                <div
                  className={`input-shell ${errors.displayName ? "input-shell--error" : ""}`}
                >
                  <input
                    id="display-name"
                    name="display_name"
                    autoComplete="name"
                    value={displayName}
                    onChange={(event) => setDisplayName(event.target.value)}
                    placeholder="Например, Анна Иванова"
                    maxLength={80}
                    aria-invalid={Boolean(errors.displayName)}
                    aria-describedby={errors.displayName ? "display-name-error" : undefined}
                  />
                </div>
                {errors.displayName && (
                  <span className="field-error" id="display-name-error">
                    {errors.displayName}
                  </span>
                )}
              </>
            )}
            <label
              className={isRegister ? "field-label field-label--spaced" : "field-label"}
              htmlFor="nickname"
            >
              Никнейм
            </label>
            <div className={`input-shell ${errors.nickname ? "input-shell--error" : ""}`}>
              <span className="input-prefix">@</span>
              <input
                id="nickname"
                name="nickname"
                autoComplete="username"
                autoCapitalize="none"
                spellCheck={false}
                value={nickname}
                onChange={(event) => setNickname(event.target.value)}
                placeholder="Например, alex_42"
                aria-invalid={Boolean(errors.nickname)}
                aria-describedby={errors.nickname ? "nickname-error" : undefined}
              />
            </div>
            {errors.nickname && (
              <span className="field-error" id="nickname-error">
                {errors.nickname}
              </span>
            )}

            <label className="field-label field-label--spaced" htmlFor="password">
              Пароль
            </label>
            <div className={`input-shell ${errors.password ? "input-shell--error" : ""}`}>
              <input
                id="password"
                name="password"
                type="password"
                autoComplete={isRegister ? "new-password" : "current-password"}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                placeholder={isRegister ? "Придумайте пароль" : "Введите пароль"}
                aria-invalid={Boolean(errors.password)}
                aria-describedby={
                  errors.password ? "password-help password-error" : "password-help"
                }
              />
            </div>
            {isRegister && (
              <p className="field-help" id="password-help">
                Не менее 8 символов: буква, цифра и специальный символ
              </p>
            )}
            {errors.password && (
              <span className="field-error" id="password-error">
                {errors.password}
              </span>
            )}

            {requestError && (
              <p className="form-alert" role="alert">
                {requestError}
              </p>
            )}

            <button
              className="button button--primary button--wide auth-submit"
              type="submit"
              disabled={submitting}
            >
              {submitting
                ? "Подождите…"
                : isRegister
                  ? "Создать аккаунт"
                  : "Войти в пространство"}
              {!submitting && <Icon name="arrow-up" size={17} />}
            </button>
          </form>

          <p className="auth-terms">
            Продолжая, вы соглашаетесь общаться уважительно
            <br />и поддерживать атмосферу взаимопомощи.
          </p>
        </div>
        <div className="auth-footer">
          <span>© 2026 Study Social</span>
          <span>Создано для тех, кто учится вместе</span>
        </div>
      </section>
    </main>
  );
}
