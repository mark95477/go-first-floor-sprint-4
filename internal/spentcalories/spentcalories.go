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
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 3 {
		return 0, "", time.Duration(0), fmt.Errorf("invalid input format")
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, "", time.Duration(0), fmt.Errorf("failed to convert steps to integer")
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("steps must be greater than 0")
	}
	duration, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		return 0, "", time.Duration(0), fmt.Errorf("failed to parse duration")
	}
	if duration <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("duration must be greater than 0")
	}
	return steps, dataSplit[1], duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {

		return 0
	}
	if height <= 0 {

		return 0
	}
	calcStepLength := height * stepLengthCoefficient
	return float64(steps) * calcStepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {

		return 0
	}
	if steps <= 0 {

		return 0
	}
	if height <= 0 {

		return 0
	}
	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeTraining, duration, err := parseTraining(data)
	if err != nil {

		return "", fmt.Errorf("invalid input format")
	}
	if height <= 0 {

		return "", fmt.Errorf("height must be greater than 0")
	}
	if weight <= 0 {

		return "", fmt.Errorf("weight must be greater than 0")
	}
	switch typeTraining {
	case "Бег":
		d := distance(steps, height)
		m := meanSpeed(steps, height, duration)
		r, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", fmt.Errorf("error calculating calories for running")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeTraining, duration.Hours(), d, m, r), nil
	case "Ходьба":
		d := distance(steps, height)
		m := meanSpeed(steps, height, duration)
		r, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println("error calculating calories for walking:", err)
			return "", fmt.Errorf("error calculating calories for walking")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeTraining, duration.Hours(), d, m, r), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0")
	}
	if height <= 0 {

		return 0, fmt.Errorf("height must be greater than 0")
	}
	if weight <= 0 {

		return 0, fmt.Errorf("weight must be greater than 0")
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("steps must be greater than 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0")
	}
	if height <= 0 {

		return 0, fmt.Errorf("height must be greater than 0")
	}
	if weight <= 0 {

		return 0, fmt.Errorf("weight must be greater than 0")
	}
	return (weight * meanSpeed(steps, height, duration) * duration.Minutes()) / minInH * walkingCaloriesCoefficient, nil
}
