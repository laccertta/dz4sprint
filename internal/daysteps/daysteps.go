package daysteps

import (
	"time"
	"fmt"
	"strconv"
	"strings"
	"errors"
	"log"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	parts := strings.Split(data, ",")//Алгоритм 1.
	if len(parts) != 2 { //Алгоритм 2.
		return 0, 0, errors.New("некорректный формат данных")
	}
	steps, err := strconv.Atoi(parts[0])//Алгоритм 3.
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {//Алгоритм 4.
		return 0, 0, errors.New("количество шагов должно быть больше 0")
	}
	duration, err := time.ParseDuration(parts[1])//Алгоритм 5.
    if err != nil {
		return 0, 0, err
    }
    if duration <= 0 {
		return 0, 0, errors.New("длительнсть шага должна быть больше 0")
}
return steps, duration, nil//Алгоритм 6.
}
func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data) //Алгоритм 1.
	if err != nil {
		log.Println("ошибка ", err)
		return ""
	} 
	if steps <= 0 {  //Алгоритм 2.
		 log.Println("некорректное количество шагов")
		return  ""
	}
	if duration <= 0 {  //Алгоритм 2.
		 log.Println("некорректная продолжительность")
		return  ""
	}
	 

	distanceM := float64(steps) * stepLength //Алгоритм 3.
	distanceKm := distanceM / mInKm //Алгоритм 4.

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration) //Алгоритм 5.
    if err !=nil {
		log.Println("ошибка ", err)
		return ""
	}
	
	result := fmt.Sprintf( //Алгоритм 6.
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories,
	)
	return result
}
