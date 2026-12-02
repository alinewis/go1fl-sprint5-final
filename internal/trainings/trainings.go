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
	personaldata.Personal
	Steps        int
	TrainingType string
	Duration     time.Duration
}

func (t *Training) Parse(datastring string) (err error) {
	input := strings.Split(datastring, ",")

	if len(input) != 3 {
		return fmt.Errorf("incorrect number of arguments")
	}

	steps, err := strconv.Atoi(input[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("invalid value of steps")
	}

	t.Steps = steps
	t.TrainingType = input[1]

	dur, err := time.ParseDuration(input[2])
	if err != nil {
		return err
	}

	if dur <= 0 {
		return fmt.Errorf("invalid value of duration")
	}

	t.Duration = dur
	return nil
}

func (t Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	hours := t.Duration.Hours()

	var cal float64
	var err error

	switch t.TrainingType {
	case "Бег":
		cal, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case "Ходьба":
		cal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType) +
		fmt.Sprintf("Длительность: %.2f ч.\n", hours) +
		fmt.Sprintf("Дистанция: %.2f км.\n", dist) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", speed) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", cal)

	return result, nil
}
