// Package daysteps реализует парсинг строки о прогулках и формирует информацию о них.
package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps содержит данные о дневных прогулках и пользователе.
type DaySteps struct {
	Steps    int           // количество шагов пользователя
	Duration time.Duration // продолжительность прогулки
	personaldata.Personal
}

// Parse парсит строку с данными о прогулке и заполняет структуру.
func (ds *DaySteps) Parse(datastring string) (err error) {
	data := strings.Split(datastring, ",")
	if len(data) != 2 {
		return errors.New("invalid input format")
	}
	ds.Steps, err = strconv.Atoi(data[0])
	if err != nil {
		return err
	}
	if ds.Steps <= 0 {
		return errors.New("the number of steps must be greater than 0")
	}
	ds.Duration, err = time.ParseDuration(data[1])
	if err != nil {
		return err
	}
	if ds.Duration <= 0 {
		return errors.New("activity duration must be greater than 0")
	}
	return nil
}

// ActionInfo возвращает строку с данными о прогулке.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories), nil
}
