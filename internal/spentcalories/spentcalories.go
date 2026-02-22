package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("invalid format data training")
	}
	//Парсим шаги
	steps, err := strconv.Atoi(parts[0])
	if err != nil || steps <= 0 {
		return 0, "", 0, fmt.Errorf("invalid steps value: %w", err)
	}
	activity := parts[1]
	// Парсим time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil || duration <= 0 {
		return 0, "", 0, fmt.Errorf("invalid duration format: %w", err)
	}

	return steps, activity, duration, nil
}

// distance вычисляет дистанцию в километрах на основе количества шагов и роста
func distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient

	distanceM := float64(steps) * stepLength

	return distanceM / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	//Проверка чтобы скорость больше нуля была
	if duration <= 0 {
		return 0
	}

	// Получаем дистанцию в километрах
	dist := distance(steps, height)

	// Преобразуем продолжительность в часы и вычисляем скорость
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// Получаем шаги, тип активности и продолжительность
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка парсинга данных:", err)
		return "", err
	}
	// Вычисляем дистанцию и скорость
	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	// Вычисляем калории в зависимости от типа активности
	var calories float64
	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	// Формируем строку
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), dist, speed, calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Invalid data")
	}
	speed := meanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()

	calories := (weight * speed * durationMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// Проверка корректности входных данных
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Invalid data")
	}
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil

}
