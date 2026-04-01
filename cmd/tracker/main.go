package main

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// ---------------------- КОНСТАНТЫ ----------------------

// stepLength — базовая длина шага (в метрах)
const stepLength = 0.65

// stepLengthCoefficient — коэффициент длины шага относительно роста пользователя
const stepLengthCoefficient = 0.45

// mInKm — метров в километре
const mInKm = 1000

// minInH — минут в часе
const minInH = 60

// walkingCaloriesCoefficient — коэффициент расхода калорий для ходьбы
const walkingCaloriesCoefficient = 0.5

// ---------------------- DAYSTEPS ----------------------

// parsePackage принимает строку формата "шаги,длительность" и возвращает:
// - количество шагов (int)
// - продолжительность активности (time.Duration)
// - ошибку, если данные некорректные
func parsePackage(data string) (int, time.Duration, error) {
	// Разделяем строку на два элемента: шаги и длительность
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data format")
	}

	// Преобразуем первый элемент в int — количество шагов
	steps, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || steps <= 0 {
		return 0, 0, errors.New("steps must be > 0")
	}

	// Преобразуем второй элемент в time.Duration — длительность
	duration, err := time.ParseDuration(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, err
	}

	return steps, duration, nil
}

// distance вычисляет пройденную дистанцию в километрах с учетом роста пользователя
func distance(steps int, height float64) float64 {
	// Длина шага = рост * коэффициент
	stepLen := height * stepLengthCoefficient
	// Дистанция = количество шагов * длина шага (в метрах) / 1000 для перевода в км
	return float64(steps) * stepLen / mInKm
}

// meanSpeed вычисляет среднюю скорость (км/ч)
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	// скорость = дистанция / время (в часах)
	return distance(steps, height) / duration.Hours()
}

// DayActionInfo формирует строку с информацией о дневной активности
func DayActionInfo(data string, weight, height float64) string {
	// Парсим строку для получения шагов и длительности
	steps, duration, err := parsePackage(data)
	if err != nil {
		return "Ошибка: " + err.Error()
	}

	if steps <= 0 {
		return "Ошибка: steps must be > 0"
	}

	// Вычисляем дистанцию и скорость
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	// Рассчитываем калории, потраченные на прогулку
	calories, err := WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return "Ошибка: " + err.Error()
	}

	// Формируем строку с итогами
	return fmt.Sprintf(
		"Шаги: %d | Дистанция: %.2f км | Скорость: %.2f км/ч | Калории: %.2f",
		steps, dist, speed, calories,
	)
}

// ---------------------- SPENTCALORIES ----------------------

// parseTraining парсит строку "шаги,вид активности,длительность"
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

// RunningSpentCalories рассчитывает калории для бега
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка корректности входных данных
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, height, duration)

	// Формула расчета калорий для бега
	return (weight * speed * duration.Minutes()) / minInH, nil
}

// WalkingSpentCalories рассчитывает калории для ходьбы
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input")
	}

	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	calories *= walkingCaloriesCoefficient

	return calories, nil
}

// TrainingInfo формирует строку с информацией о тренировке
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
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

	// Формируем итоговую строку с параметрами тренировки
	return fmt.Sprintf(
		"Тип: %s | Длительность: %.2f ч | Дистанция: %.2f км | Скорость: %.2f км/ч | Калории: %.2f",
		activity, duration.Hours(), dist, speed, calories,
	), nil
}

// ---------------------- MAIN ----------------------
func main() {
	weight := 84.6
	height := 1.87

	// Список дневной активности
	input := []string{
		"678,0h50m",
		"792,1h14m",
		"1078,1h30m",
		"7830,2h40m",
		",3456",
		"12:40:00, 3456",
		"something is wrong",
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

	// Список тренировок
	trainings := []string{
		"3456,Ходьба,3h00m",
		"something is wrong",
		"678,Бег,0h5m",
		"1078,Бег,0h10m",
		",3456 Ходьба",
		"7892,Ходьба,3h10m",
		"15392,Бег,0h45m",
	}

	fmt.Println("Журнал тренировок")
	var trainingLog []string
	for _, v := range trainings {
		info, err := TrainingInfo(v, weight, height)
		if err != nil {
			log.Printf("не получилось получить информацию о тренировке: %v", err)
			continue
		}
		trainingLog = append(trainingLog, info)
	}
	for _, v := range trainingLog {
		fmt.Println(v)
	}
}
