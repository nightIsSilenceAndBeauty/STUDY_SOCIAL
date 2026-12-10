import type { ProfileVisibility } from "../api/types";

const nicknamePattern = /^[A-Za-z0-9_]{3,32}$/;
const visibilityValues: ProfileVisibility[] = ["public", "shared_groups", "private"];

export function normalizeNickname(value: string): string {
  return value.trim().replace(/^@/, "");
}

export interface ValidationErrors {
  displayName?: string;
  nickname?: string;
  password?: string;
}

export function validateCredentials(
  nickname: string,
  password: string,
  isRegistration: boolean,
  displayName = "",
): ValidationErrors {
  const errors: ValidationErrors = {};
  if (isRegistration && !displayName.trim()) {
    errors.displayName = "Введите имя для отображения.";
  } else if (isRegistration && [...displayName.trim()].length > 80) {
    errors.displayName = "Имя не должно превышать 80 символов.";
  }
  if (!nicknamePattern.test(nickname)) {
    errors.nickname = "Используйте 3–32 латинские буквы, цифры или знак _ без пробелов.";
  }

  const passwordBytes = new TextEncoder().encode(password).length;
  if (password.length === 0) {
    errors.password = "Введите пароль.";
  } else if (isRegistration && [...password].length < 8) {
    errors.password = "Пароль должен содержать не менее 8 символов.";
  } else if (passwordBytes > 72) {
    errors.password = "Пароль не должен превышать 72 байта.";
  } else if (isRegistration) {
    const missing: string[] = [];
    if (!/\p{L}/u.test(password)) missing.push("букву");
    if (!/\p{Nd}/u.test(password)) missing.push("цифру");
    if (!/[\p{P}\p{S}]/u.test(password)) missing.push("специальный символ");
    if (missing.length > 0) {
      errors.password = `Пароль должен содержать минимум: ${missing.join(", ")}.`;
    }
  }
  return errors;
}

export function validateProfile(input: {
  displayName: string;
  about: string;
  visibility: string;
}): Record<string, string> {
  const errors: Record<string, string> = {};
  if (!input.displayName.trim()) {
    errors.displayName = "Укажите имя для отображения.";
  } else if ([...input.displayName.trim()].length > 80) {
    errors.displayName = "Имя не должно превышать 80 символов.";
  }
  if ([...input.about].length > 500) {
    errors.about = "Описание не должно превышать 500 символов.";
  }
  if (!visibilityValues.includes(input.visibility as ProfileVisibility)) {
    errors.visibility = "Выберите доступный вариант видимости.";
  }
  return errors;
}
