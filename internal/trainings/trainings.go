// Package trainings реализует парсинг строки о тренировках и формирует информацию о них.
package trainings

import (
	"errors"
	"time"

	"fmt"
	"strconv"
	"strings"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training содержит данные о тренировке.
type Training struct {
	Steps        int           // количество шагов, проделанных за тренировку
	TrainingType string        // тип тренировки(бег или ходьба)
	Duration     time.Duration // длительность тренировки
	personaldata.Personal
}

// Parse парсит строку с данными о тренировке и заполняет структуру.
func (t *Training) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 3 {
		return errors.New("invalid input format")
	}
	t.Steps, err = strconv.Atoi(data[0])
	if err != nil {
		return err
	}
	if t.Steps <= 0 {
		return errors.New("the number of steps must be greater than 0")
	}
	t.TrainingType = data[1]
	t.Duration, err = time.ParseDuration(data[2])
	if err != nil {
		return err
	}
	if t.Duration <= 0 {
		return errors.New("activity duration must be greater than 0")
	}
	return nil
}

// ActionInfo возвращает информацию о тренировке.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var (
		calories float64
		err      error
	)
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories), nil
}
