// Package when reads the times of a schedule: a few plain sentences, or the five
// fields of cron.
package when

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/robfig/cron/v3"
)

// Help is what a mistake says, with what is understood.
const Help = `write it like "every day at 03:00", "every monday, friday at 08:30", "every month on day 1 at 04:00", "every 15 minutes", "every 2 hours", or as cron does: "0 3 * * *"`

// most is how long the text can be.
const most = 200

var (
	days    = []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}
	often   = regexp.MustCompile(`^every (?:(\d{1,2}) )?(minute|hour)s?$`)
	atTime  = regexp.MustCompile(`^every (.+) at (\d{1,2}):(\d\d)$`)
	monthly = regexp.MustCompile(`^month on day (\d{1,2})$`)
	fields  = regexp.MustCompile(`^[0-9a-z*,/-]+( [0-9a-z*,/-]+){4}$`)
)

// Times says when something happens.
type Times struct {
	text  string
	times cron.Schedule
}

// String is the text, always written in the same way.
func (t Times) String() string { return t.text }

// Next is the first time after another one, in the time zone of that one.
func (t Times) Next(after time.Time) time.Time { return t.times.Next(after) }

// Parse reads one of the sentences of Help.
func Parse(text string) (Times, error) {
	if len(text) > most {
		return Times{}, errors.New("the time is too long: " + Help)
	}
	text = strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(text, ",", ", "))), " ")
	spec, err := specOf(text)
	if err != nil {
		return Times{}, err
	}
	if spec == "" {
		if text = strings.ReplaceAll(text, ", ", ","); !fields.MatchString(text) {
			return Times{}, fmt.Errorf("%q is not a time that is understood: %s", text, Help)
		}
		spec = text
	}
	times, err := cron.ParseStandard(spec)
	if err != nil {
		return Times{}, fmt.Errorf("%q is not a time that is understood (%w): %s", text, err, Help)
	}
	if times.Next(time.Now()).IsZero() {
		return Times{}, fmt.Errorf("%q never happens", text)
	}
	return Times{text, times}, nil
}

// specOf is a sentence as cron writes it, or nothing if it is not one.
func specOf(text string) (string, error) {
	if m := often.FindStringSubmatch(text); m != nil {
		n, whole := 1, 60
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		if m[2] == "hour" {
			whole = 24
		}
		// Of another number, the last wait of the hour or of the day would be shorter.
		if n < 1 || n >= whole || whole%n != 0 {
			return "", fmt.Errorf("every %d %ss does not fit in %d: use a number that divides it, such as 2, 3, 4, 6 or 12", n, m[2], whole)
		}
		if m[2] == "hour" {
			return fmt.Sprintf("0 */%d * * *", n), nil
		}
		return fmt.Sprintf("*/%d * * * *", n), nil
	}
	m := atTime.FindStringSubmatch(text)
	if m == nil {
		return "", nil
	}
	hour, _ := strconv.Atoi(m[2])
	minute, _ := strconv.Atoi(m[3])
	if hour > 23 || minute > 59 {
		return "", fmt.Errorf("there is no %s:%s: the hours go from 00:00 to 23:59", m[2], m[3])
	}
	at := fmt.Sprintf("%d %d ", minute, hour)
	if d := monthly.FindStringSubmatch(m[1]); d != nil {
		if n, _ := strconv.Atoi(d[1]); n < 1 || n > 31 {
			return "", fmt.Errorf("there is no day %s in a month", d[1])
		}
		return at + d[1] + " * *", nil
	}
	switch m[1] {
	case "day":
		return at + "* * *", nil
	case "weekday":
		return at + "* * 1-5", nil
	}
	var of []string
	for _, name := range strings.Split(m[1], ", ") {
		i := slices.Index(days, name)
		if i < 0 {
			return "", fmt.Errorf("%q is not a day of the week: %s", name, Help)
		}
		of = append(of, strconv.Itoa(i))
	}
	return at + "* * " + strings.Join(of, ","), nil
}
