package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	datastringSlise := strings.Split(datastring, ",")
	if len(datastringSlise) != 3 {
		return fmt.Errorf("wrong number")
	}
	numberSteps, err := strconv.Atoi(datastringSlise[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if numberSteps <= 0 {
		return fmt.Errorf("wrong amount of steps")
	}

	t.Steps = numberSteps
	t.TrainingType = datastringSlise[1]

	timeTraining, err := time.ParseDuration(datastringSlise[2])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if timeTraining <= 0{
		return fmt.Errorf("wrong time")
	}
	t.Duration = timeTraining
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	mSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType{
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil{
			return "", fmt.Errorf("spentenergy.RunningSpentCalories(): %w", err)
		}
		return fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		 t.TrainingType, t.Duration.Hours(), distance, mSpeed, calories), nil
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil{
			return "", fmt.Errorf("spentenergy.WalkingSpentCalories(): %w", err)
		}
		return fmt.Sprintf("Тип тренировки: %v\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distance, mSpeed, calories), nil
	default:
		return "", fmt.Errorf("unknown type of training")
	}

}
