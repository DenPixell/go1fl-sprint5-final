package spentenergy

import (
	"errors"
	"log"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		err := errors.New("the number of steps must be positive")
		log.Println(err)
		return 0, err
	}
	if weight <= 0 {
		err := errors.New("the weight must be positive")
		log.Println(err)
		return 0, err
	}
	if height <= 0 {
		err := errors.New("growth must be positive")
		log.Println(err)
		return 0, err
	}
	if duration <= 0 {
		err := errors.New("duration must be positive")
		log.Println(err)
		return 0, err
	}

	speed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()

	baseCalories := (weight * speed * durationMin) / minInH
	calories := baseCalories * walkingCaloriesCoefficient

	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("the number of steps must be positive")
	}
	if weight <= 0 {
		return 0, errors.New("the weight must be positive")
	}
	if height <= 0 {
		return 0, errors.New("growth must be positive")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}
	speed := MeanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	calories := (weight * speed * durationMin) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	dist := Distance(steps, height)

	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	return dist / hours
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	dist := (float64(steps) * stepLength) / mInKm

	return dist
}
