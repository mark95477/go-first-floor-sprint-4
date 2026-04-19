package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	cal "github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 2 {
		return 0, time.Duration(0), fmt.Errorf("invalid input format")
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, time.Duration(0), fmt.Errorf("failed to convert steps to integer")
	}
	if steps <= 0 {
		return 0, time.Duration(0), fmt.Errorf("steps must be greater than 0")
	}
	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return 0, time.Duration(0), fmt.Errorf("failed to parse duration")
	}
	if duration <= 0 {
		return 0, time.Duration(0), fmt.Errorf("duration must be greater than 0")
	}
	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println(err)
		return ""
	}
	distance := float64(steps) * stepLength / mInKm
	calories, err := cal.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}
	if weight <= 0 {
		log.Println(err)
		return ""
	}
	if height <= 0 {
		log.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
}
