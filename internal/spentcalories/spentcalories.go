package spentcalories

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов
const (
	lenStep                    = 0.65 // Длина шака
	mInKm                      = 1000 // Метров в километре
	minInH                     = 60   // Минут в часе
	stepLengthCoefficient      = 0.45 // Коэффициент длины шага
	walkingCaloriesCoefficient = 0.5  // Коэффициент расхода каллорий
)

// Парсит данные тренировки
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 { // Проверяем корректность
		return 0, "", 0, errors.New("invalid data format")
	}
	// Парсим колличество шагов
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, errors.New("steps must be > 0")
	}

	activity := parts[1]
	// Парсим длительность
	duration, err := time.ParseDuration(parts[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, errors.New("invalid duration")
	}

	return steps, activity, duration, nil
}

// Рассчитывает дистанцию в киломметрах
func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	return float64(steps) * stepLen / mInKm
}

// Средняя скорость
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

// Рассчитывает калории для бега
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, height, duration)
	return weight * speed * duration.Hours(), nil
}

// РАссчитывает калории для ходьбы
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, height, duration)
	return weight * speed * duration.Hours() * walkingCaloriesCoefficient, nil
}

// Формирует отчет о тренировке
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	var calories float64

	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), dist, speed, calories,
	), nil
}
