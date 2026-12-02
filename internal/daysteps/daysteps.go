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
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	input := strings.Split(datastring, ",")

	if len(input) != 2 {
		return fmt.Errorf("incorrect number of arguments")
	}

	steps, err := strconv.Atoi(input[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}

	if steps <= 0 {
		return fmt.Errorf("invalid value of steps")
	}

	ds.Steps = steps

	dur, err := time.ParseDuration(input[1])
	if err != nil {
		return err
	}

	if dur <= 0 {
		return fmt.Errorf("invalid value of duration")
	}

	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	cal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", dist) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", cal)

	return result, nil
}
