package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	width  = 7
	height = 6
)

func main() {
	now := time.Now()

	var month int
	var year int

	flag.IntVar(&month, "month", int(now.Month()), "month number")
	flag.IntVar(&month, "m", int(now.Month()), "alias for -month")

	flag.IntVar(&year, "year", now.Year(), "calendar year")
	flag.IntVar(&year, "y", now.Year(), "alias for -year")

	flag.Parse()

	if month < 1 || month > 12 {
		fmt.Fprintln(os.Stderr, "month must be between 1 and 12")
		os.Exit(2)
	}

	t := time.Date(
		year,
		time.Month(month),
		1,
		0, 0, 0, 0,
		now.Location(),
	)

	// t := time.Now().AddDate(0, -11, 0) // checks
	PrintMonthYear(t)
	PrintDayNames()

	cdg := NewCalendarDayGrid(t)
	cdg.Show()
}

type CalendarDayGrid struct {
	nodes []CalendarDay
	w, h  int
	t     time.Time
}

type CalendarDay struct {
	idx, day       int
	isCurrentMonth bool
}

func NewCalendarDay(idx, day int, isCurrentMonth bool) CalendarDay {
	return CalendarDay{idx, day, isCurrentMonth}
}

func (cd CalendarDay) String() string {
	text := strconv.Itoa(cd.day)

	var styles []string

	if cd.isWeekend() {
		styles = append(styles, red)
	}

	if !cd.isCurrentMonth {
		styles = append(styles, underline)
	}

	styled := StyledString(text, styles...)

	return fmt.Sprintf("%*s%s", 3-len(text), "", styled)
}

func (cd CalendarDay) isWeekend() bool {
	switch cd.idx % 7 {
	case 5, 6:
		return true
	default:
		return false
	}
}

func (cdg CalendarDayGrid) size() int {
	return cdg.w * cdg.h
}

// Half-interval
type Range struct {
	l, r int
}

func (cdg CalendarDayGrid) curMonthRange() Range {
	t := cdg.t
	firstDay := t.AddDate(0, 0, -(t.Day() - 1)).Weekday()
	dayNums := time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day() // Number of days in month

	if firstDay == 0 {
		firstDay = 7
	}

	firstDay = firstDay - 1
	return Range{int(firstDay), int(firstDay) + dayNums}
}

func (cdg CalendarDayGrid) Show() {
	t := cdg.t
	firstDayOfMonth := t.AddDate(0, 0, -(t.Day() - 1))

	l, r := cdg.curMonthRange().l, cdg.curMonthRange().r
	for i := range cdg.size() {
		var flag bool
		if l <= i && i < r {
			flag = true
		}

		// Calendar lines can be sometimes of height six! Early return if needn't 6th line
		if i/width != 0 && i%width == 0 && !flag {
			return
		}

		day := firstDayOfMonth.AddDate(0, 0, -l+i).Day()
		cdg.nodes = append(cdg.nodes, NewCalendarDay(i, day, flag))

		fmt.Print(cdg.nodes[i].String())
		if i%width == width-1 {
			fmt.Println()
		} else {
			fmt.Print(" ")
		}
	}
}

func NewCalendarDayGrid(t time.Time) CalendarDayGrid {
	// Is best-practice to do so to make complex init for objjects further?
	return CalendarDayGrid{make([]CalendarDay, 0, width*height), width, height, t}
}

func PrintMonthYear(t time.Time) {
	line := fmt.Sprintf("%s, %d", t.Month(), t.Year())
	// len is valid too coz of ASCII
	// l := utf8.RuneCountInString(line)
	fmt.Printf("%*s\n", (27+len(line))/2, line)
}

const (
	red       = "31"
	gray      = "90"
	underline = "4"
	reset     = "\033[0m"
)

func StyledString(s string, styles ...string) string {
	if len(styles) == 0 {
		return s
	}

	return "\033[" + strings.Join(styles, ";") + "m" + s + reset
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
