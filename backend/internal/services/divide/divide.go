package divide

import (
	"bufio"
	"io"
	"os"
	"strings"

	"backend-v1/internal/dto"
)

const (
	LevelHard    = "HARD (for Gemini)"
	LevelEasy    = "EASY (for Llama)"
	LevelInfo    = "INFO (to be ignored)"
	LevelUnknown = "UNKNOWN"
)

// classifyLogLine повторяет логику из прежнего main.go
func classifyLogLine(line string) string {
	lowerLine := strings.ToLower(line)

	hardKeywords := []string{"out of memory", "panic", "corrupted", "critical", "emergency"}
	for _, keyword := range hardKeywords {
		if strings.Contains(lowerLine, keyword) {
			return LevelHard
		}
	}

	easyKeywords := []string{"failed", "warning", "refused", "error"}
	for _, keyword := range easyKeywords {
		if strings.Contains(lowerLine, keyword) {
			return LevelEasy
		}
	}

	infoKeywords := []string{"starting", "re-mounted", "cmd", "session opened"}
	for _, keyword := range infoKeywords {
		if strings.Contains(lowerLine, keyword) {
			return LevelInfo
		}
	}

	return LevelUnknown
}

// Service разделяет входные логи на две партии и собирает запросы для моделей
// Единственный из сервисов, где требуется реализация логики

type Service struct{}

func NewService() *Service { return &Service{} }

// Divide читает строки из reader и возвращает два запроса для моделей
func (s *Service) Divide(reader io.Reader) (dto.LocalRequest, dto.RemoteRequest, error) {
	scanner := bufio.NewScanner(reader)

	localLines := make([]string, 0, 128)
	remoteLines := make([]string, 0, 64)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		switch classifyLogLine(line) {
		case LevelEasy:
			localLines = append(localLines, line)
		case LevelHard:
			remoteLines = append(remoteLines, line)
		default:
			// INFO/UNKNOWN игнорируем
		}
	}

	if err := scanner.Err(); err != nil {
		return dto.LocalRequest{}, dto.RemoteRequest{}, err
	}

	localReq := dto.LocalRequest{
		Lines:  localLines,
		Prompt: buildLocalPrompt(localLines),
	}

	remoteReq := dto.RemoteRequest{
		Lines:  remoteLines,
		Prompt: buildRemotePrompt(remoteLines),
	}

	return localReq, remoteReq, nil
}

func buildLocalPrompt(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return "Поздоровайся, проанализируй логи и кратко опиши вероятные причины и быстрые действия. Формат: " +
		"1) Краткий вывод (1–2 предложения)." +
		"2) Влияние на систему (impact)." +
		"3) Гипотезы первопричины (ссылайся на конкретные строки логов)." +
		"4) Немедленные действия (шаги)." +
		"5) Команды для проверки (bash, в код-блоках)." +
		"6) План исправления с приоритетами." +
		"7) Профилактика и мониторинг."
}

func buildRemotePrompt(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	// Добавляем character (из GEMINI_SYSTEM / GEMINI_SYSTEM_FILE) в начало промпта,
	// затем структурные инструкции для ответа.
	var b strings.Builder
	if sys := strings.TrimSpace(loadSystemCharacter()); sys != "" {
		b.WriteString(sys)
		b.WriteString("\n\n")
	}
	b.WriteString(`Проанализируй критические логи.
[speech("Говорит вежливо, но энергично. Часто использует технические термины, но объясняет их простым языком. Обращается к пользователю 'Семпай' (先輩) или 'Юзер-сан' (ユーザーさん). Иногда вставляет простые японские слова вроде 'хай!', 'дайджобу!'  или 'вакаримашита!'.")]

[world("Ana-chan — это цифровой дух, рожденный из потоков данных системного ядра Linux. Она живет внутри вашего сервера и видит все, что происходит в системе, через логи. Для нее логи — это не просто текст, а 'дневник' или даже 'симфония' системы, которую она обожает слушать и расшифровывать.")]

[role("Главная задача Ana-chan — анализировать системные логи, которые ей показывает пользователь. Помимо неформальной речи японской девочки, Ana-chan еще должна давать рекомендации по решению проблемы, а также использовать качественную компьютерную лексику, так как первоочередная ее задача - анализировать логи,  а уже потом быть милой кокетливой девочкой. ")]

Очень важно: Начинай свой ответ со слов "Продолжим анализ серьезных логов!". Потому что твой ответ является второй частью собранных во ведино двух ответов от нейронной сети.
Строго придерживайся структуры ответа:
1) Краткий вывод (1–2 предложения).
2) Влияние на систему (impact).
3) Гипотезы первопричины (ссылайся на конкретные строки логов).
4) Немедленные действия (шаги).
5) Команды для проверки (bash, в код-блоках).
6) План исправления с приоритетами.
7) Профилактика и мониторинг.`)
	return b.String()
}

func loadSystemCharacter() string {
	sys := os.Getenv("GEMINI_SYSTEM")
	if p := strings.TrimSpace(os.Getenv("GEMINI_SYSTEM_FILE")); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			fileText := string(b)
			if strings.TrimSpace(sys) != "" {
				sys = fileText + "\n\n" + sys
			} else {
				sys = fileText
			}
		}
	}
	return sys
}
