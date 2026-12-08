package main

// нужно автоматическое определение смены добавить
// эта программа считает сколько у меня есть свободного времени на работе
import (
	"fmt"
	"log"
	"time"
	_ "time/tzdata"
)

func main() {
	lost := 0 // оставшееся количество крыжек
	layout := "3:04pm"
	loc, err := time.LoadLocation("Europe/Moscow")
	now := time.Now().In(loc)
	manufacturedArticleTime, err := time.ParseDuration("55m")
	if err != nil {
		log.Fatal(err)
	}
	var stopHour int
	if now.After(time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		6, 30, 0, 0, loc,
	)) && now.Before(
		now.Year(),
		now.Month(),
		now.Day(),
		14, 0, 0, 0, loc,
	) {
		stopHour = 14
	}

	end := time.Date(
		now.Year(),
		now.Month(),
		now.Day(),
		stopHour, 0, 0, 0,
		loc,
	)
	// считает время до установленной даты - 6 декабря. Но сегодня, допутсим, уже 8 декабря. Нужно сегодняшнюю дату, 11 вечера устанавливать для рассчёта
	untilTime := time.Until(end)
	fmt.Println("I have time is:", untilTime)
	fmt.Println("Input:")
	fmt.Println("How match lids need make?")
	fmt.Scanln(&lost)
	fmt.Println("Now:", now.Format(layout))
	fmt.Println("Stop working:", end.Format(layout))
	fmt.Println("Lost time:", untilTime)
	//для начала сколько я успею сделать крыжек до этого времени
	manufacturedArticleNumbers := 0
	timeTemp := now
	for i := 1; i <= lost; i++ {
		timeTemp = timeTemp.Add(manufacturedArticleTime)
		if timeTemp.After(end) {
			break
		} else {
			manufacturedArticleNumbers++
		}
	}
	fmt.Println()
	fmt.Println("Calculation:")
	fmt.Println("I can make", manufacturedArticleNumbers)
	fmt.Println("I`ll finish at", timeTemp.Format("3:04 pm"))

	fmt.Printf("I have time to the rest %v\n", end.Sub(timeTemp)) // нужно не выводить секунды

}
