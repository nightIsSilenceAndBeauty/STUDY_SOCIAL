package main

type userFixture struct {
	Nickname    string
	DisplayName string
	About       string
	Visibility  string
}

var (
	demoOwner = userFixture{
		Nickname:    "demo_alex",
		DisplayName: "Алексей Орлов",
		About:       "Изучаю Go и участвую в учебном проекте",
		Visibility:  "public",
	}
	demoSharedMember = userFixture{
		Nickname:    "demo_maria",
		DisplayName: "Мария Соколова",
		About:       "Интересуюсь backend-разработкой",
		Visibility:  "shared_groups",
	}
	demoPrivateMember = userFixture{
		Nickname:    "demo_ivan",
		DisplayName: "Иван Петров",
		About:       "Участник учебной группы",
		Visibility:  "private",
	}
	demoPublicMember = userFixture{
		Nickname:    "demo_lena",
		DisplayName: "Елена Волкова",
		About:       "Изучаю React и TypeScript",
		Visibility:  "public",
	}
	demoSharedMemberTwo = userFixture{
		Nickname:    "demo_pavel",
		DisplayName: "Павел Смирнов",
		About:       "Готовлюсь к экзаменам и изучаю PostgreSQL",
		Visibility:  "shared_groups",
	}
	demoTemporaryMember = userFixture{
		Nickname:    "demo_temp",
		DisplayName: "Временный участник",
		About:       "Аккаунт для демонстрации приглашения и исключения",
		Visibility:  "public",
	}
	demoUsers = []userFixture{
		demoOwner,
		demoSharedMember,
		demoPrivateMember,
		demoPublicMember,
		demoSharedMemberTwo,
		demoTemporaryMember,
	}
	demoGroups = []groupFixture{
		{
			Key:     "go",
			Title:   "Демо: Go и проект",
			Owner:   demoOwner.Nickname,
			Members: []string{demoSharedMember.Nickname, demoPrivateMember.Nickname, demoPublicMember.Nickname},
		},
		{
			Key:     "frontend",
			Title:   "Демо: Frontend-практика",
			Owner:   demoSharedMember.Nickname,
			Members: []string{demoPublicMember.Nickname, demoSharedMemberTwo.Nickname},
		},
		{
			Key:     "exam",
			Title:   "Демо: Подготовка к экзамену",
			Owner:   demoSharedMemberTwo.Nickname,
			Members: []string{demoPrivateMember.Nickname, demoSharedMember.Nickname},
		},
	}
	demoDirectChats = []directChatFixture{
		{Key: "alex-maria", Owner: demoOwner.Nickname, Peer: demoSharedMember.Nickname},
		{Key: "maria-lena", Owner: demoSharedMember.Nickname, Peer: demoPublicMember.Nickname},
		{Key: "ivan-pavel", Owner: demoPrivateMember.Nickname, Peer: demoSharedMemberTwo.Nickname},
	}
	demoMessages = []messageFixture{
		{ChatType: "group", ChatKey: "go", Sender: demoOwner.Nickname, RequestID: "80000000-0000-4000-8000-000000000001", Body: "Предлагаю обсудить структуру Go-проекта"},
		{ChatType: "group", ChatKey: "go", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000002", Body: "Я подготовила несколько вариантов"},
		{ChatType: "group", ChatKey: "go", Sender: demoPrivateMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000003", Body: "Посмотрю и добавлю замечания"},
		{ChatType: "direct", ChatKey: "alex-maria", Sender: demoOwner.Nickname, RequestID: "80000000-0000-4000-8000-000000000004", Body: "Привет! Отправил план в группу"},
		{ChatType: "direct", ChatKey: "alex-maria", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000005", Body: "Спасибо, сейчас посмотрю"},
		{ChatType: "group", ChatKey: "go", Sender: demoPublicMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000006", Body: "Добавила ссылки на материалы"},
		{ChatType: "group", ChatKey: "frontend", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000007", Body: "Разобьём интерфейс на небольшие компоненты"},
		{ChatType: "group", ChatKey: "frontend", Sender: demoPublicMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000008", Body: "Я займусь формой регистрации"},
		{ChatType: "group", ChatKey: "frontend", Sender: demoSharedMemberTwo.Nickname, RequestID: "80000000-0000-4000-8000-000000000009", Body: "Подготовлю варианты состояния загрузки"},
		{ChatType: "group", ChatKey: "frontend", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000010", Body: "Договорились, проверим адаптивность"},
		{ChatType: "group", ChatKey: "exam", Sender: demoSharedMemberTwo.Nickname, RequestID: "80000000-0000-4000-8000-000000000011", Body: "Какие темы повторяем сегодня?"},
		{ChatType: "group", ChatKey: "exam", Sender: demoPrivateMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000012", Body: "Начну с транзакций и индексов"},
		{ChatType: "group", ChatKey: "exam", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000013", Body: "Я подготовлю короткие задачи"},
		{ChatType: "group", ChatKey: "exam", Sender: demoSharedMemberTwo.Nickname, RequestID: "80000000-0000-4000-8000-000000000014", Body: "Добавил вопросы по нормализации"},
		{ChatType: "direct", ChatKey: "maria-lena", Sender: demoSharedMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000015", Body: "Как продвигается форма?"},
		{ChatType: "direct", ChatKey: "maria-lena", Sender: demoPublicMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000016", Body: "Основной сценарий уже готов"},
		{ChatType: "direct", ChatKey: "ivan-pavel", Sender: demoPrivateMember.Nickname, RequestID: "80000000-0000-4000-8000-000000000017", Body: "Нашёл пример по транзакциям"},
		{ChatType: "direct", ChatKey: "ivan-pavel", Sender: demoSharedMemberTwo.Nickname, RequestID: "80000000-0000-4000-8000-000000000018", Body: "Отлично, добавлю его в заметки"},
		{ChatType: "group", ChatKey: "go", Sender: demoOwner.Nickname, RequestID: "80000000-0000-4000-8000-000000000019", Body: "Встречаемся завтра после лекции"},
	}
)

type groupFixture struct {
	Key     string
	Title   string
	Owner   string
	Members []string
}

type directChatFixture struct {
	Key   string
	Owner string
	Peer  string
}

type messageFixture struct {
	ChatType  string
	ChatKey   string
	Sender    string
	RequestID string
	Body      string
}
