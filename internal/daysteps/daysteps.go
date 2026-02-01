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
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("Некорректные данные")
	}

	stepsStr, durationStr := parts[0], parts[1]

	// Парсинг количества шагов
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, errors.New("Ошибка преобразования шагов в число")
	}
	if steps <= 0 {
		return 0, 0, errors.New("Прогулка не начата, шагов <1")
	}

	// Парсинг продолжительности прогулки
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return 0, 0, errors.New("Ошибка длительности прогулки")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	if data == "" {
		log.Println("Некорректные данные")
		return ""
	}
	if weight <= 0 {
		log.Println("Ошибка: вес не может быть отрицательным")
		return ""
	}
	if height <= 0 {
		log.Println("Ошибка: рост не может быть отрицательным")
		return ""
	}

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println("Прогулка не начата, шагов <1")
		return ""
	}
	if duration <= 0 {
		log.Println("Ошибка длительности прогулки")
		return ""
	}

	//Вычисление дистанции в метрах
	distanceM := float64(steps) * stepLength
	//Переводим дистанцию в метрах в км
	distanceKm := distanceM / mInKm

	//Считаем калории
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	//Формируем вывод итоговых показателей
	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		steps, distanceKm, calories,
	)

	return result
}
