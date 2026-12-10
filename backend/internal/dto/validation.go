package dto

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Validator interface {
	Validate() error
}

func validateNickname(nickname string) error {
	if nickname != strings.TrimSpace(nickname) {
		return errors.New("должен быть без пробелов в начале и конце")
	}
	if len(nickname) < 3 || len(nickname) > 32 {
		return errors.New("длина должна быть от 3 до 32 символов")
	}
	for _, char := range nickname {
		if (char < 'a' || char > 'z') &&
			(char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') && char != '_' {
			return errors.New("разрешены только латинские буквы, цифры и знак _")
		}
	}
	return nil
}

func validateRequiredText(field, value string, maxLength int) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s: поле обязательно", field)
	}
	if utf8.RuneCountInString(trimmed) > maxLength {
		return fmt.Errorf("%s: длина не должна превышать %d символов", field, maxLength)
	}
	return nil
}

func validateOptionalText(field, value string, maxLength int) error {
	if utf8.RuneCountInString(value) > maxLength {
		return fmt.Errorf("%s: длина не должна превышать %d символов", field, maxLength)
	}
	return nil
}

func validatePassword(password string, registration bool) error {
	if password == "" {
		return errors.New("Пароль: поле обязательно")
	}
	if registration && utf8.RuneCountInString(password) < 8 {
		return errors.New("Пароль: длина должна быть не менее 8 символов")
	}
	if len(password) > 72 {
		return errors.New("Пароль: длина не должна превышать 72 байта")
	}
	if registration {
		var hasLetter, hasDigit, hasSpecial bool
		for _, char := range password {
			hasLetter = hasLetter || unicode.IsLetter(char)
			hasDigit = hasDigit || unicode.IsDigit(char)
			hasSpecial = hasSpecial || unicode.IsPunct(char) || unicode.IsSymbol(char)
		}

		missing := make([]string, 0, 3)
		if !hasLetter {
			missing = append(missing, "букву")
		}
		if !hasDigit {
			missing = append(missing, "цифру")
		}
		if !hasSpecial {
			missing = append(missing, "специальный символ")
		}
		if len(missing) > 0 {
			return fmt.Errorf("Пароль: должен содержать минимум %s", strings.Join(missing, ", "))
		}
	}
	return nil
}
