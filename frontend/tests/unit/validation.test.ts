import { describe, expect, it } from "vitest";
import {
  normalizeNickname,
  validateCredentials,
  validateProfile,
} from "../../src/shared/lib/validation";

describe("normalizeNickname", () => {
  it("trims whitespace and one leading at-sign", () => {
    expect(normalizeNickname("  @student_1  ")).toBe("student_1");
  });

  it("does not remove an at-sign from the middle of a nickname", () => {
    expect(normalizeNickname("student@1")).toBe("student@1");
  });
});

describe("validateCredentials", () => {
  it.each(["abc", "a".repeat(32)])("accepts a valid nickname: %s", (nickname) => {
    expect(validateCredentials(nickname, "Valid123!", true, "Анна")).toEqual({});
  });

  it.each(["ab", "a".repeat(33), "никнейм", "has space", "has-dash"])(
    "rejects an invalid nickname: %s",
    (nickname) => {
      expect(validateCredentials(nickname, "Valid123!", true, "Анна").nickname).toBeDefined();
    },
  );

  it("requires a display name for registration and allows exactly 80 characters", () => {
    expect(validateCredentials("student_1", "Valid123!", true, " ").displayName).toBe(
      "Введите имя для отображения.",
    );
    expect(validateCredentials("student_1", "Valid123!", true, "А".repeat(80))).toEqual({});
    expect(
      validateCredentials("student_1", "Valid123!", true, "А".repeat(81)).displayName,
    ).toBe("Имя не должно превышать 80 символов.");
  });

  it.each([
    ["", "Введите пароль."],
    ["short1!", "Пароль должен содержать не менее 8 символов."],
    ["lettersOnly", "Пароль должен содержать минимум: цифру, специальный символ."],
    ["12345678", "Пароль должен содержать минимум: букву, специальный символ."],
    ["Password1", "Пароль должен содержать минимум: специальный символ."],
  ])("rejects registration password %j with a precise reason", (password, message) => {
    expect(validateCredentials("student_1", password, true, "Анна").password).toBe(message);
  });

  it("accepts a password with a Unicode letter, digit, and special character", () => {
    expect(validateCredentials("student_1", "Пароль12!", true, "Анна")).toEqual({});
  });

  it("limits password size by UTF-8 bytes", () => {
    expect(validateCredentials("student_1", "А".repeat(37), false).password).toBe(
      "Пароль не должен превышать 72 байта.",
    );
    expect(validateCredentials("student_1", "A".repeat(72), false)).toEqual({});
  });

  it("requires a password for login without applying registration complexity rules", () => {
    expect(validateCredentials("student_1", "", false).password).toBe("Введите пароль.");
    expect(validateCredentials("student_1", "simple", false)).toEqual({});
  });
});

describe("validateProfile", () => {
  const validProfile = {
    displayName: "Анна Иванова",
    about: "Изучаю биологию",
    visibility: "shared_groups",
  };

  it("accepts a valid profile and the exact field limits", () => {
    expect(
      validateProfile({
        displayName: "А".repeat(80),
        about: "Б".repeat(500),
        visibility: "private",
      }),
    ).toEqual({});
  });

  it("reports required name, name length, description length, and unsupported visibility", () => {
    expect(validateProfile({ ...validProfile, displayName: "  " }).displayName).toBe(
      "Укажите имя для отображения.",
    );
    expect(validateProfile({ ...validProfile, displayName: "А".repeat(81) }).displayName).toBe(
      "Имя не должно превышать 80 символов.",
    );
    expect(validateProfile({ ...validProfile, about: "Б".repeat(501) }).about).toBe(
      "Описание не должно превышать 500 символов.",
    );
    expect(validateProfile({ ...validProfile, visibility: "friends" }).visibility).toBe(
      "Выберите доступный вариант видимости.",
    );
  });
});
