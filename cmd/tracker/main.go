package main

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	lenStep                    = 0.65 // длина шага в метрах
	mInKm                      = 1000 // метров в километре
	minInH                     = 60   // минут в часе
	walkingCaloriesCoefficient = 0.5  // коэффициент для ходьбы
)

// ---------------------- DAYSTEPS ----------------------

// parseDayPackage разбивает строку "шаги,длительность" на шаги и duration
func parseDayPackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data format")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return 0, 0, errors.New("steps must be > 0")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, err
	}

	return steps, duration, nil
}

// distance возвращает дистанцию в километрах
func distance(steps int) float64 {
	return float64(steps) * lenStep / mInKm
}

// meanSpeed возвращает среднюю скорость (км/ч)
func meanSpeed(steps int, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps) / duration.Hours()
}

// DayActionInfo возвращает информацию о дневной активности
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parseDayPackage(data)
	if err != nil {
		return "Ошибка: " + err.Error()
	}

	dist := distance(steps)
	speed := meanSpeed(steps, duration)

	return fmt.Sprintf("Шаги: %d | Дистанция: %.2f км | Скорость: %.2f км/ч", steps, dist, speed)
}

// parseTraining разбивает строку "шаги,активность,длительность"
func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data format")
	}

	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return 0, "", 0, errors.New("steps must be > 0")
	}

	activity := strings.TrimSpace(parts[1])

	duration, err := time.ParseDuration(strings.TrimSpace(parts[2]))
	if err != nil {
		return 0, "", 0, err
	}

	return steps, activity, duration, nil
}

// TrainingInfo возвращает информацию о тренировке с калориями
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	dist := distance(steps)
	speed := meanSpeed(steps, duration)

	var calories float64
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Тип: %s | Длительность: %.2f ч | Дистанция: %.2f км | Скорость: %.2f км/ч | Калории: %.2f",
		activity, duration.Hours(), dist, speed, calories,
	), nil
}

// RunningSpentCalories считает калории для бега
func RunningSpentCalories(steps int, weight float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

// WalkingSpentCalories считает калории для ходьбы
func WalkingSpentCalories(steps int, weight float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

// ---------------------- MAIN ----------------------
func main() {
	weight := 84.6
	height := 1.87

	// ----- Дневная активность -----
	input := []string{
		"678,0h50m",
		"792,1h14m",
		"1078,1h30m",
		"7830,2h40m",
		",3456",              // некорректная строка
		"12:40:00, 3456",     // некорректная строка
		"something is wrong", // некорректная строка
	}

	fmt.Println("Активность в течение дня")
	var dayActionsLog []string
	for _, v := range input {
		info := DayActionInfo(v, weight, height)
		dayActionsLog = append(dayActionsLog, info)
	}

	for _, v := range dayActionsLog {
		fmt.Println(v)
	}

	// ----- Тренировки -----
	trainings := []string{
		"3456,Ходьба,3h00m",
		"something is wrong",
		"678,Бег,0h5m",
		"1078,Бег,0h10m",
		",3456 Ходьба",
		"7892,Ходьба,3h10m",
		"15392,Бег,0h45m",
	}

	var trainingLog []string
	for _, v := range trainings {
		info, err := TrainingInfo(v, weight, height)
		if err != nil {
			log.Printf("не получилось получить информацию о тренировке: %v", err)
			continue
		}
		trainingLog = append(trainingLog, info)
	}

	fmt.Println("Журнал тренировок")
	for _, v := range trainingLog {
		fmt.Println(v)
	}
}
