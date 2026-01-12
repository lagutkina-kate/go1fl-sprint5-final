package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	datastringSl := strings.Split(datastring, ",")
	if len(datastringSl) != 2 {
		return fmt.Errorf("wrong number")
	}
	numberSteps, err := strconv.Atoi(datastringSl[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if numberSteps <= 0 {
		return fmt.Errorf("wrong amount of steps")
	}
	ds.Steps = numberSteps

	timeTraining, err := time.ParseDuration(datastringSl[1])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if timeTraining <= 0 {
		return fmt.Errorf("wrong time")
	}
	ds.Duration = timeTraining

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("spentenergy.WalkingSpentCalories(): %w", err)
	}

	return fmt.Sprintf("Количество шагов: %v.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
