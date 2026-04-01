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

// Константы для рассчетов
const (
	stepLength = 0.65 // Длина шага
	mInKm      = 1000 // Количество метров в километре
)

// Парсит строку с данными за день
func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	// Проверяем корректность
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data format")
	}

	// Парсим колличество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, 0, errors.New("steps must be > 0")
	}
	// Парсим длительность
	duration, err := time.ParseDuration(parts[1])
	if err != nil || duration <= 0 {
		return 0, 0, errors.New("invalid duration")
	}

	return steps, duration, nil
}

// Рассчитывает дистанцию в км по колличеству шагов
func distance(steps int) float64 {
	return float64(steps) * stepLength / mInKm
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	dist := distance(steps)
	// Считаем калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, dist, calories,
	)
}
