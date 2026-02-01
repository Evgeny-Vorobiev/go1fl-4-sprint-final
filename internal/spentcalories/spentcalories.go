package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("Некорректные данные")
	}

	stepsStr, activity, durationStr := parts[0], parts[1], parts[2]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, errors.New("Ошибка преобразования шагов в число")
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("Прогулка не начата, шагов <1")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, errors.New("Ошибка длительности прогулки")
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("Продолжительность не может быть отрицательной")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	if height <= 0 {
		return 0
	}
	stepLen := height * stepLengthCoefficient
	return (float64(steps) * stepLen) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if height <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}
	distanceKm := distance(steps, height)
	hours := duration.Hours()
	return distanceKm / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	if weight <= 0 {
		return "", errors.New("Вес не может быть отрицательным")
	}
	if height <= 0 {
		return "", errors.New("Рост не может быть отрицательным")
	}

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var distKm, speedKmH, calories float64

	distKm = distance(steps, height)
	speedKmH = meanSpeed(steps, height, duration)

	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println("Ошибка при расчёте калорий для ходьбы:", err)
			return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println("Ошибка при расчёте калорий для бега:", err)
			return "", err
		}
	default:
		log.Println(err)
		return "", errors.New("неизвестный тип тренировки")
	}

	// Формируем строку с информацией о тренировке
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		activity, duration.Hours(), distKm, speedKmH, calories,
	)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Некорректные данные для расчета потраченный каллорий при беге")
	}
	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := (weight * speed * minutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("Некорректные данные для расчета потраченный каллорий при ходьбе")
	}

	runningCalories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return runningCalories * walkingCaloriesCoefficient, nil
}
