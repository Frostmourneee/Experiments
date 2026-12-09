package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func main() {
	PrintMonthName(time.Now())
	PrintDayNames()
	PrintDayNums()
}

func PrintDayNums() {
	var DaysPrinted uint
	time.Now()
	for i := 1; i <= 31; i++ {
		if DaysPrinted%7 == 5 || DaysPrinted%7 == 6 {
			PrintRedString(strconv.Itoa(i), 3)
		} else {
			fmt.Printf("%3d", i)
		}

		if DaysPrinted%7 == 6 {
			fmt.Println()
		} else {
			fmt.Print(" ")
		}

		DaysPrinted++
	}

	fmt.Println()
}

func PrintMonthName(t time.Time) {
	fmt.Printf("%17s\n", t.Month())
}

const (
	red   = "\033[31m"
	reset = "\033[0m"
)

func PrintRedString(s string, w int) {
	fmt.Printf("%s%*s%s", red, w, s, reset)
}

func PrintDayNames() {
	dayNames := []string{
		"Mon",
		"Tue",
		"Wed",
		"Thu",
		"Fri",
		"Sat",
		"Sun",
	}
	fmt.Println(strings.Join(dayNames, " "))
}
