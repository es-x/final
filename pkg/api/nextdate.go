package api

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

const layout = "20060102"

func afterNow(date, now time.Time) bool {
	//if date.After(now) || date.Equal(now) {
	//	return true
	//}
	if date.After(now) {
		return true
	}
	return false
}

func endOfMonth(date time.Time, d int) time.Time {
	y, m, _ := date.Date()
	result := time.Date(y, m+1, d+1, 0, 0, 0, 0, time.UTC)
	return result
}

func weekdayISO(w time.Weekday) int {
	if w == time.Sunday {
		return 7
	}
	return int(w)
}

func minTime(times []time.Time) time.Time {

	mn := times[0]

	for _, t := range times {
		if t.Before(mn) {
			mn = t
		}
	}
	return mn
}

func multiParse(s string) ([]int, error) {
	var strI []int

	strM := strings.Split(s, ",")

	for _, v := range strM {
		v = strings.TrimSpace(v)
		i, err := strconv.Atoi(v)
		if err != nil {
			return nil, errors.New("ошибка преобразования слайса в целое число")
		}
		strI = append(strI, i)
	}
	sort.Ints(strI)
	return strI, nil
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	var interval int
	var weekdayDST []int
	var mindate []time.Time

	var days []int
	var month [13]bool
	var months []int

	date, err := time.Parse(layout, dstart)
	if err != nil {
		return "", err
	}

	str := strings.Split(repeat, " ")

	switch {

	case str[0] == "w":

		if len(str) < 2 {
			return "", errors.New("необходимо указать день недели")
		}

		weekdayDST, err = multiParse(str[1])
		if err != nil {
			return "", err
		}

		for _, i := range weekdayDST {
			if i > 7 || i < 1 {
				return "", errors.New("превышен максимально допустимый интервал, исп. от 1 до 7")
			}
			date, _ = time.Parse(layout, dstart)
			for {
				weekday := weekdayISO(date.Weekday())
				if afterNow(date, now) && weekday == i {
					break
				}
				date = date.AddDate(0, 0, 1)

			}
			mindate = append(mindate, date)
		}
		date = minTime(mindate)

	case str[0] == "m":
		if len(str) < 2 {
			return "", errors.New("необходимо указать число")
		}
		days, err = multiParse(str[1])
		if err != nil {
			return "", err
		}

		for {
			if afterNow(date, now) {

				match := false

				for _, d := range days {
					if !((d >= 1 && d <= 31) || d == -1 || d == -2) {
						return "", errors.New("недопустимый день месяца")
					}
					if d == -1 || d == -2 {
						if date.Day() == endOfMonth(date, d).Day() {
							match = true
							break
						}
					} else {
						if date.Day() == d {
							match = true
							break
						}
					}
				}
				if match {
					break
				}
			}

			date = date.AddDate(0, 0, 1)
		}

		if len(str) == 3 {
			months, err = multiParse(str[2])
			if err != nil {
				return "", err
			}
			for _, i := range months {
				if !(i >= 1 && i <= 12) {
					return "", errors.New("недопустимый  месяц")
				}
				month[i] = true
			}

			for {
				if afterNow(date, now) && month[date.Month()] {

					match := false

					for _, d := range days {
						if d == -1 || d == -2 {
							if date.Day() == endOfMonth(date, d).Day() {
								match = true
								break
							}
						} else {
							if date.Day() == d {
								match = true
								break
							}
						}
					}

					if match {
						break
					}
				}
				date = date.AddDate(0, 0, 1)
			}
		}
		if len(str) > 3 {
			return "", errors.New("неверный формат 'm 1 1' ")
		}

	case str[0] == "y":
		interval = 1
		for {
			date = date.AddDate(interval, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case str[0] == "d":
		if len(str) == 1 {
			return "", errors.New("не указан интервал в днях")
		}
		interval, err = strconv.Atoi(str[1])
		if err != nil {
			return "", errors.New("ошибка преобразования в целое число")
		}

		if interval > 400 || interval < 1 {
			return "", errors.New("превышен максимально допустимый интервал")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
	case strings.TrimSpace(str[0]) == "" || str == nil:
		for {

			if afterNow(date, now) {
				break
			}
			date = date.AddDate(0, 0, 1)
		}
	default:
		return "", errors.New("недопустимый символ")
	}
	return date.Format(layout), nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	nowVals, okNow := q["now"]
	dateVals, okDate := q["date"]
	repeatVals, okRepeat := q["repeat"]

	if !okDate || len(dateVals) == 0 || dateVals[0] == "" {
		http.Error(w, "date обязателен", http.StatusBadRequest)
		return
	}
	if !okRepeat || len(repeatVals) == 0 || repeatVals[0] == "" {
		http.Error(w, "repeat обязателен", http.StatusBadRequest)
		return
	}

	var now time.Time

	if !okNow || len(nowVals) == 0 || nowVals[0] == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(layout, nowVals[0])
		if err != nil {
			http.Error(w, "неверный формат now", http.StatusBadRequest)
			return
		}
	}

	res, err := NextDate(now, dateVals[0], repeatVals[0])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	_, _ = w.Write([]byte(res))
}
