package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// разделение строки
	parts := strings.Split(data, ",")
	// проверка длины слайса
	if len(parts) != 2 {
		return 0, 0, errors.New("некорректный формат данных")
	}
	// приобразование количества шагов в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, errors.New("некорректный формат данных")
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть положительным")
	}
	// преобразование продолжительности в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil || duration <= 0 {
		return 0, 0, errors.New("некорректная продолжительность")
	}
	// возврат результатов
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// получить данные с помощью parsePackage()
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	// проверить количество шагов
	if steps <= 0 {
		return ""
	}
	// вычислить дистанцию
	distanceInMeters := float64(steps) * stepLength
	distanceInKm := distanceInMeters / mInKm
	// вычислить калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	// обработка ошибки
	if err != nil {
		log.Println(err)
		return ""
	}
	// сформировать и вернуть результат
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceInKm, calories)
}
