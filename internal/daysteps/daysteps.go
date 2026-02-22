package daysteps

import (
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

// Функция принимает строку
// которая содержит количество шагов и продолжительность прогулки в формате 3h50m
// Возвращает три значения:
// int — количество шагов
// time.Duration — продолжительность прогулки.
// error — ошибку, если что-то пошло не так.
func parsePackage(data string) (int, time.Duration, error) {
	//разделяем строку по запятой
	sliceData := strings.Split(data, ",")
	if len(sliceData) != 2 {
		return 0, 0, fmt.Errorf("Invalid data")
	}
	// Парсим шаги
	stepCount, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, 0, err
	}
	if stepCount <= 0 {
		return 0, 0, fmt.Errorf("Steps count must be greater zero")
	}
	//Парсим время
	timeCount, err := time.ParseDuration(sliceData[1])
	if err != nil || timeCount <= 0 {
		return 0, 0, fmt.Errorf("Invalid time")
	}
	return stepCount, timeCount, nil

}

// Функция парсит строку с данными
// вычисляет дистанцию в километрах и количество потраченных калорий и возвращает отформатированную строку
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Print("parsing error")
		return ""
	}
	distanceM := float64(steps) * stepLength
	distanceKM := distanceM / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Print("WalkingSpentCalories error", err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKM, calories)
}
