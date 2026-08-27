package utils

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	commontypes "github.com/thetroott/troott-common-go/types"
)

func TimeToMinutes(hour int, minute int, second int) float64 {
	return ToDecimal(float64(hour*3600+minute*60+second)/60, 2)
}

func RangeFromMinutes(duration float64) commontypes.DateRange {
	start := time.Now()
	end := start.Add(time.Duration(duration * float64(time.Minute)))
	return commontypes.DateRange{Start: start, End: end, Diff: end.Sub(start).Minutes()}
}

func DateToWord(date any) string {
	parsed, err := parseDate(date)
	if err != nil {
		return "Invalid Date"
	}
	return parsed.String()
}

func DateToWordRaw() string { return time.Now().String() }

func DaysOfWeek() []commontypes.DayName {
	return []commontypes.DayName{{ID: 0, Name: "sunday"}, {ID: 1, Name: "monday"}, {ID: 2, Name: "tuesday"}, {ID: 3, Name: "wednesday"}, {ID: 4, Name: "thursday"}, {ID: 5, Name: "friday"}, {ID: 6, Name: "saturday"}}
}

func MonthsOfYear() []commontypes.DayName {
	return []commontypes.DayName{{ID: 0, Name: "january"}, {ID: 1, Name: "february"}, {ID: 2, Name: "march"}, {ID: 3, Name: "april"}, {ID: 4, Name: "may"}, {ID: 5, Name: "june"}, {ID: 6, Name: "july"}, {ID: 7, Name: "august"}, {ID: 8, Name: "september"}, {ID: 9, Name: "october"}, {ID: 10, Name: "november"}, {ID: 11, Name: "december"}}
}

func FormatDate(date any, formatType commontypes.FormatDateType) string {
	parsed, err := parseDate(date)
	if err != nil {
		return ""
	}
	switch formatType {
	case "basic":
		return fmt.Sprintf("%s %s, %d", ordinal(parsed.Day()), parsed.Format("Jan"), parsed.Year())
	case "datetime":
		return fmt.Sprintf("%s %s, %d %s", ordinal(parsed.Day()), parsed.Format("Jan"), parsed.Year(), parsed.Format("15:04:05 PM"))
	case "datetime-slash":
		return parsed.Format("2006/01/02 15:04:05")
	case "datetime-separated":
		return parsed.Format("2006-01-02 15:04:05")
	case "localtime":
		return parsed.Format("3:04 PM")
	case "separated":
		return parsed.Format("2006-01-02")
	case "slashed":
		return parsed.Format("2006/01/02")
	default:
		return ""
	}
}

func DateToday(value ...any) commontypes.DateToday {
	date := time.Now()
	if len(value) > 0 && value[0] != nil && fmt.Sprint(value[0]) != "" {
		if parsed, err := parseDate(value[0]); err == nil {
			date = parsed
		}
	}
	_, week := date.ISOWeek()
	return commontypes.DateToday{
		Year: date.Year(), Month: int(date.Month()), MonthName: strings.ToLower(date.Month().String()),
		Date: date.Day(), Week: week, Day: int(date.Weekday()) + 1, DayName: strings.ToLower(date.Weekday().String()),
		Hour: date.Hour(), Min: date.Minute(), Sec: date.Second(), Milli: date.Nanosecond() / int(time.Millisecond),
		ISO: date.UTC().Format(time.RFC3339Nano), Dayjs: date, DateTime: date.UnixMilli(),
	}
}

func CheckDateFormat(date string) bool {
	separator := "-"
	if strings.Contains(date, "/") {
		separator = "/"
	} else if !strings.Contains(date, "-") {
		return false
	}
	parts := strings.Split(date, separator)
	return len(parts) == 3 && len(parts[0]) == 4 && len(parts[1]) == 2 && len(parts[2]) == 2
}

func CheckTimeFormat(value string) bool {
	parts := strings.Split(value, ":")
	return len(parts) >= 2 && len(parts[0]) == 2 && len(parts[1]) == 2
}

func DateIsToday(date string) bool {
	parsed, err := parseDate(date)
	return err == nil && sameDate(time.Now(), parsed)
}

func DateIsYesterday(date string) bool {
	parsed, err := parseDate(date)
	return err == nil && sameDate(time.Now().AddDate(0, 0, -1), parsed)
}

func DateIsEqual(first string, second string) bool {
	a, errA := parseDate(first)
	b, errB := parseDate(second)
	return errA == nil && errB == nil && sameDate(a, b)
}

func DateIsPast(data commontypes.DateIsPastDTO) bool {
	current, errCurrent := parseDate(data.CurrentDate)
	compare, errCompare := parseDate(data.CompareDate)
	return errCurrent == nil && errCompare == nil && dayOnly(current).After(dayOnly(compare))
}

func DateIsFuture(today string, date string) bool {
	current, errCurrent := parseDate(today)
	compare, errCompare := parseDate(date)
	return errCurrent == nil && errCompare == nil && dayOnly(compare).After(dayOnly(current))
}

func YesterdayFromDate(date string) (string, error) {
	parsed, err := parseDate(date)
	if err != nil {
		return "", err
	}
	return parsed.AddDate(0, 0, -1).UTC().Format(time.RFC3339Nano), nil
}

func DaysFromDates(start string, end string, direction string) (int, error) {
	startDate, err := parseDate(start)
	if err != nil {
		return 0, err
	}
	endDate, err := parseDate(end)
	if err != nil {
		return 0, err
	}
	difference := endDate.Sub(startDate).Hours() / 24
	if direction == "reverse" {
		difference *= -1
	}
	return int(math.Round(difference)), nil
}

func CompareISODate(dateA string, dateB string, comparison commontypes.DateCompare) bool {
	a, errA := parseDate(dateA)
	b, errB := parseDate(dateB)
	if errA != nil || errB != nil {
		return false
	}
	switch comparison {
	case commontypes.DateEqual:
		return sameDate(a, b)
	case commontypes.DateGreaterThan:
		return a.After(b)
	case commontypes.DateGreaterEqual:
		return a.After(b) || a.Equal(b)
	case commontypes.DateLessThan:
		return a.Before(b)
	case commontypes.DateLessEqual:
		return a.Before(b) || a.Equal(b)
	default:
		return false
	}
}

func GetWeeksDates(year int, month int, weeks []commontypes.MonthsSplit) []commontypes.DatesSplit {
	result := make([]commontypes.DatesSplit, 0, len(weeks))
	for index, week := range weeks {
		item := commontypes.DatesSplit{Label: fmt.Sprintf("Week %d", index+1), Dates: make([]string, 0, len(week.Dates))}
		item.Start = time.Date(year, time.Month(month), week.Start, 0, 0, 0, 0, time.Local).UTC().Format(time.RFC3339Nano)
		item.End = time.Date(year, time.Month(month), week.End, 0, 0, 0, 0, time.Local).UTC().Format(time.RFC3339Nano)
		for _, date := range week.Dates {
			item.Dates = append(item.Dates, time.Date(year, time.Month(month), date, 0, 0, 0, 0, time.Local).UTC().Format(time.RFC3339Nano))
		}
		result = append(result, item)
	}
	return result
}

func GetDatesInRange(start string, end string) ([]string, error) {
	current, err := parseDate(start)
	if err != nil {
		return nil, err
	}
	last, err := parseDate(end)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0)
	for !current.After(last) {
		result = append(result, current.UTC().Format(time.RFC3339Nano))
		current = current.AddDate(0, 0, 1)
	}
	return result, nil
}

func GetWeeksInMonth(year int, month int) []commontypes.MonthsSplit {
	// Month is zero-based (0 = January) for compatibility with existing callers.
	monthValue := time.Month(month + 1)
	lastDay := time.Date(year, monthValue+1, 0, 0, 0, 0, 0, time.Local).Day()
	result := make([]commontypes.MonthsSplit, 0, 5)
	for start := 1; start <= lastDay; start += 7 {
		end := start + 6
		if end > lastDay {
			end = lastDay
		}
		dates := make([]int, 0, end-start+1)
		for date := start; date <= end; date++ {
			dates = append(dates, date)
		}
		result = append(result, commontypes.MonthsSplit{Start: start, End: end, Dates: dates})
	}
	return result
}

func GetDaysFromDates(then string, now string) (int, error) {
	thenDate, err := parseDate(then)
	if err != nil {
		return 0, err
	}
	nowDate, err := parseDate(now)
	if err != nil {
		return 0, err
	}
	return int(math.Floor(nowDate.Sub(thenDate).Hours() / 24)), nil
}

func FirstDayOfMonth(date ...string) commontypes.MonthBoundary {
	value := time.Now()
	if len(date) > 0 && date[0] != "" {
		if parsed, err := parseDate(date[0]); err == nil {
			value = parsed
		}
	}
	first := time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, value.Location())
	return commontypes.MonthBoundary{Date: first, Converted: DateToday(first)}
}

func LastDayOfMonth(date ...string) commontypes.MonthBoundary {
	value := time.Now()
	if len(date) > 0 && date[0] != "" {
		if parsed, err := parseDate(date[0]); err == nil {
			value = parsed
		}
	}
	last := time.Date(value.Year(), value.Month()+1, 0, 0, 0, 0, 0, value.Location())
	return commontypes.MonthBoundary{Date: last, Converted: DateToday(last)}
}

func FormatISO(value string) commontypes.ISOFormat {
	parts := strings.SplitN(value, "T", 2)
	if len(parts) != 2 {
		return commontypes.ISOFormat{}
	}
	timePart := strings.SplitN(parts[1], ".", 2)[0]
	if strings.HasSuffix(timePart, "Z") {
		timePart = strings.TrimSuffix(timePart, "Z")
	}
	return commontypes.ISOFormat{Date: parts[0], Time: timePart}
}

func DateFromWeekNumber(weekNumber int) commontypes.DateToday {
	year := time.Now().Year()
	date := isoWeekStart(year, weekNumber)
	return DateToday(date)
}

func WeekStartDate(date string) commontypes.DateToday {
	parsed, err := parseDate(date)
	if err != nil {
		return commontypes.DateToday{}
	}
	start := parsed.AddDate(0, 0, -int(parsed.Weekday()))
	return DateToday(start)
}

func WeekEndDate(date string) commontypes.DateToday {
	start := WeekStartDate(date)
	if start.ISO == "" {
		return commontypes.DateToday{}
	}
	parsed, _ := parseDate(start.ISO)
	return DateToday(parsed.AddDate(0, 0, 6))
}

func parseDate(value any) (time.Time, error) {
	switch date := value.(type) {
	case time.Time:
		return date, nil
	case *time.Time:
		if date != nil {
			return *date, nil
		}
	case int64:
		return time.UnixMilli(date), nil
	case int:
		return time.UnixMilli(int64(date)), nil
	case float64:
		return time.UnixMilli(int64(date)), nil
	}
	raw := strings.TrimSpace(fmt.Sprint(value))
	layouts := []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006/01/02 15:04:05", "2006-01-02", "2006/01/02", time.RFC1123Z, time.RFC1123}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return parsed, nil
		}
	}
	if milliseconds, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return time.UnixMilli(milliseconds), nil
	}
	return time.Time{}, fmt.Errorf("invalid date %q", raw)
}

func sameDate(first time.Time, second time.Time) bool {
	a, b := first.In(time.Local), second.In(time.Local)
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func dayOnly(value time.Time) time.Time {
	value = value.In(time.Local)
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.Local)
}

func ordinal(day int) string {
	suffix := "th"
	if day%100 < 11 || day%100 > 13 {
		switch day % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return strconv.Itoa(day) + suffix
}

func isoWeekStart(year int, week int) time.Time {
	date := time.Date(year, 1, 4, 0, 0, 0, 0, time.Local)
	date = date.AddDate(0, 0, -int(date.Weekday()-time.Monday))
	return date.AddDate(0, 0, (week-1)*7)
}
