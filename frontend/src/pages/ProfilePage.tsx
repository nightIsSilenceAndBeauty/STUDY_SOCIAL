import { useState, type FormEvent } from "react";
import { Link } from "react-router";
import { useAuth } from "../app/use-auth";
import { updateProfile } from "../shared/api/chats";
import { getApiErrorMessage } from "../shared/api/client";
import type { ProfileVisibility } from "../shared/api/types";
import { validateProfile } from "../shared/lib/validation";
import { Avatar } from "../shared/ui/Avatar";
import { Icon } from "../shared/ui/Icon";

const visibilityOptions: { value: ProfileVisibility; label: string; description: string }[] = [
  {
    value: "public",
    label: "Всем",
    description: "Профиль виден и доступен для поиска всем пользователям",
  },
  {
    value: "shared_groups",
    label: "Общим группам",
    description: "Вас найдут участники ваших общих активных групп",
  },
  {
    value: "private",
    label: "Только мне",
    description: "Профиль виден только вам; другие не смогут найти вас и добавить в чат",
  },
];

export function ProfilePage() {
  const { user, updateUser, signOut } = useAuth();
  const [displayName, setDisplayName] = useState(user?.display_name ?? "");
  const [about, setAbout] = useState(user?.about ?? "");
  const [visibility, setVisibility] = useState<ProfileVisibility>(
    user?.profile_visibility ?? "private",
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  const [saving, setSaving] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setSaved(false);
    const validationErrors = validateProfile({ displayName, about, visibility });
    setErrors(validationErrors);
    if (Object.keys(validationErrors).length > 0) return;

    setSaving(true);
    try {
      const updated = await updateProfile({
        display_name: displayName.trim(),
        about,
        profile_visibility: visibility,
      });
      updateUser(updated);
      setSaved(true);
    } catch (saveError) {
      setError(getApiErrorMessage(saveError));
    } finally {
      setSaving(false);
    }
  }

  async function handleLogout() {
    try {
      await signOut();
    } catch (logoutError) {
      setError(getApiErrorMessage(logoutError));
    }
  }

  if (!user) return null;

  return (
    <main className="profile-page">
      <header className="profile-topbar">
        <Link className="brand" to="/chats">
          <span className="brand-mark">
            <Icon name="spark" size={17} />
          </span>
          <span>
            study<span className="brand-dot">.</span>social
          </span>
        </Link>
        <div className="profile-topbar__actions">
          <Link className="button button--quiet" to="/chats">
            <Icon name="arrow-left" size={17} />К чатам
          </Link>
          <button
            className="icon-button"
            type="button"
            onClick={handleLogout}
            aria-label="Выйти"
          >
            <Icon name="logout" />
          </button>
        </div>
      </header>
      <div className="profile-layout">
        <section className="profile-intro">
          <span className="eyebrow">ВАШ ПРОФИЛЬ</span>
          <h1>
            Покажите,
            <br />
            кто вы <em>есть.</em>
          </h1>
          <p>
            Поделитесь тем, что вам интересно
            <br />
            Настройки видимости помогут выбрать, с кем этим делиться
          </p>
          <div className="profile-preview">
            <Avatar name={displayName || user.nickname} size="large" />
            <div>
              <strong>{displayName || user.nickname}</strong>
              <span>@{user.nickname}</span>
              {about && <p>{about}</p>}
            </div>
          </div>
          <div className="profile-private-note">
            <Icon name="settings" size={17} />
            <span>Вы всегда можете изменить видимость профиля</span>
          </div>
        </section>

        <section className="profile-form-card">
          <div className="profile-form-card__heading">
            <span className="eyebrow">ИНФОРМАЦИЯ</span>
            <h2>Настройки профиля</h2>
            <p>Эти данные помогут участникам узнать вас лучше</p>
          </div>
          <form className="profile-form" onSubmit={submit} noValidate>
            <div className="profile-form__row">
              <div>
                <label className="field-label" htmlFor="profile-nickname">
                  Никнейм
                </label>
                <p className="field-help">Его нельзя изменить</p>
              </div>
              <div className="input-shell input-shell--disabled">
                <span className="input-prefix">@</span>
                <input id="profile-nickname" value={user.nickname} disabled />
              </div>
            </div>
            <div className="profile-form__row">
              <div>
                <label className="field-label" htmlFor="display-name">
                  Имя для отображения
                </label>
                <p className="field-help">До 80 символов</p>
              </div>
              <div>
                <input
                  className={`text-input ${errors.displayName ? "text-input--error" : ""}`}
                  id="display-name"
                  value={displayName}
                  onChange={(event) => setDisplayName(event.target.value)}
                  maxLength={80}
                  aria-invalid={Boolean(errors.displayName)}
                />
                {errors.displayName && (
                  <span className="field-error">{errors.displayName}</span>
                )}
              </div>
            </div>
            <div className="profile-form__row profile-form__row--top">
              <div>
                <label className="field-label" htmlFor="about">
                  О себе
                </label>
                <p className="field-help">Коротко расскажите о своих интересах</p>
              </div>
              <div>
                <textarea
                  className={`textarea ${errors.about ? "textarea--error" : ""}`}
                  id="about"
                  rows={4}
                  maxLength={500}
                  value={about}
                  onChange={(event) => setAbout(event.target.value)}
                  placeholder="Например: изучаю биологию, люблю командные проекты…"
                  aria-invalid={Boolean(errors.about)}
                />
                <span className="character-count">{[...about].length}/500</span>
                {errors.about && <span className="field-error">{errors.about}</span>}
              </div>
            </div>
            <fieldset className="visibility-fieldset">
              <legend className="field-label">Кто видит профиль</legend>
              <div className="visibility-options">
                {visibilityOptions.map((option) => (
                  <label
                    className={`visibility-option ${visibility === option.value ? "is-selected" : ""}`}
                    key={option.value}
                  >
                    <input
                      type="radio"
                      name="visibility"
                      value={option.value}
                      checked={visibility === option.value}
                      onChange={() => setVisibility(option.value)}
                    />
                    <span className="radio-indicator" />
                    <span>
                      <strong>{option.label}</strong>
                      <small>{option.description}</small>
                    </span>
                  </label>
                ))}
              </div>
              {errors.visibility && <span className="field-error">{errors.visibility}</span>}
            </fieldset>
            {error && (
              <p className="form-alert" role="alert">
                {error}
              </p>
            )}
            {saved && (
              <p className="success-message" role="status">
                <Icon name="check" size={16} />
                Изменения сохранены.
              </p>
            )}
            <div className="profile-form__footer">
              <span>Изменения сохраняются только после нажатия кнопки</span>
              <button className="button button--primary" type="submit" disabled={saving}>
                {saving ? "Сохраняем…" : "Сохранить изменения"}
              </button>
            </div>
          </form>
        </section>
      </div>
    </main>
  );
}
