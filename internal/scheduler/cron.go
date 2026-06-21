package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func nextFire(cronExpr string, from time.Time) (time.Time, error) {
	fields := strings.Fields(cronExpr)
	if len(fields) != 5 {
		return time.Time{}, fmt.Errorf("cron must have 5 fields: %q", cronExpr)
	}

	minField := fields[0]
	hourField := fields[1]
	domField := fields[2]
	monthField := fields[3]
	dowField := fields[4]

	t := from.Truncate(time.Minute).Add(time.Minute)

	deadline := from.Add(2 * 365 * 24 * time.Hour)
	for t.Before(deadline) {
		if matchField(minField, t.Minute()) &&
			matchField(hourField, t.Hour()) &&
			matchField(domField, t.Day()) &&
			matchField(monthField, int(t.Month())) &&
			matchDOW(dowField, t.Weekday()) {
			return t, nil
		}
		t = t.Add(time.Minute)
	}

	return time.Time{}, fmt.Errorf("no fire time found for %q within 2 years", cronExpr)
}

func matchField(field string, val int) bool {
	if field == "*" {
		return true
	}
	for _, part := range strings.Split(field, ",") {
		if strings.Contains(part, "/") {
			parts := strings.SplitN(part, "/", 2)
			step, err := strconv.Atoi(parts[1])
			if err != nil {
				continue
			}
			start := 0
			if parts[0] != "*" {
				start, err = strconv.Atoi(parts[0])
				if err != nil {
					continue
				}
			}
			if val >= start && (val-start)%step == 0 {
				return true
			}
			continue
		}
		if strings.Contains(part, "-") {
			parts := strings.SplitN(part, "-", 2)
			lo, err := strconv.Atoi(parts[0])
			if err != nil {
				continue
			}
			hi, err := strconv.Atoi(parts[1])
			if err != nil {
				continue
			}
			if val >= lo && val <= hi {
				return true
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil {
			continue
		}
		if n == val {
			return true
		}
	}
	return false
}

func matchDOW(field string, dow time.Weekday) bool {
	if field == "*" {
		return true
	}
	dayNum := int(dow)
	return matchField(field, dayNum)
}
