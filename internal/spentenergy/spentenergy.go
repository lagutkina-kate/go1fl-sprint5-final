package spentenergy

import (
	"fmt"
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
		return 0, fmt.Errorf("wrong amount of steps")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("wrong weight")
	}
	if height <= 0 {
		return 0, fmt.Errorf("wrong height")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("wrong time")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	timeMinets := duration.Minutes()

	calories := (weight * averageSpeed * timeMinets) / minInH

	caloriesOnWalking := calories * walkingCaloriesCoefficient

	return caloriesOnWalking, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("wrong amount of steps")
	}
	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("wrong number of weight or height")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("wrong time")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	tMinets := duration.Minutes()

	calories := (weight * averageSpeed * tMinets) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	t := duration.Seconds()
	if t <= 0 {
		return 0
	}

	distanceActiv := Distance(steps, height)

	tHours := duration.Hours()

	averageSpeed := distanceActiv / tHours
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	lenStep := stepLengthCoefficient * height

	distance := float64(steps) * lenStep
	distance = distance / mInKm
	return distance
}
