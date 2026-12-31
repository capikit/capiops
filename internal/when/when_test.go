package when

import (
	"strings"
	"testing"
	"time"
)

func TestNext(t *testing.T) {
	from := time.Date(2026, 12, 30, 10, 7, 30, 0, time.UTC) // a wednesday
	for text, want := range map[string]string{
		"every minute":                  "2026-12-30 10:08",
		"every 15 minutes":              "2026-12-30 10:15",
		"every hour":                    "2026-12-30 11:00",
		"Every 6  hours":                "2026-12-30 12:00",
		"every day at 3:00":             "2026-12-31 03:00",
		"every day at 10:07":            "2026-12-31 10:07",
		"every day at 23:59":            "2026-12-30 23:59",
		"every weekday at 08:00":        "2026-12-31 08:00",
		"every sunday at 08:00":         "2027-01-03 08:00",
		"every monday,friday at 08:30":  "2027-01-01 08:30",
		"every month on day 1 at 04:00": "2027-01-01 04:00",
		"every month on day 31 at 4:00": "2026-12-31 04:00",
		"0 3 * * *":                     "2026-12-31 03:00",
		"*/20 9-17 * * mon-fri":         "2026-12-30 10:20",
		"0 3 1,15 * *":                  "2027-01-01 03:00",
	} {
		w, err := Parse(text)
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if got := w.Next(from).Format("2006-01-02 15:04"); got != want {
			t.Errorf("%s: %s, not %s", text, got, want)
		}
		if again, err := Parse(w.String()); err != nil || again.String() != w.String() || !again.Next(from).Equal(w.Next(from)) {
			t.Errorf("%s: written as %q, which is something else: %v", text, w, err)
		}
	}
}

func TestNotUnderstood(t *testing.T) {
	for text, want := range map[string]string{
		"":                               "not a time",
		"tomorrow":                       "not a time",
		"every 7 minutes":                "does not fit",
		"every 0 hours":                  "does not fit",
		"every 24 hours":                 "does not fit",
		"every day at 24:00":             "there is no 24:00",
		"every day at 10:60":             "there is no 10:60",
		"every funday at 10:00":          "not a day",
		"every monday friday at 1:00":    "not a day",
		"every month on day 32 at 01:00": "no day 32",
		"every month on day 0 at 01:00":  "no day 0",
		"0 0 31 2 *":                     "never happens",
		"61 * * * *":                     "not a time",
		"* * * *":                        "not a time",
		"@every 1s":                      "not a time",
		"TZ=UTC 0 3 * * *":               "not a time",
		strings.Repeat("1,", 200):        "too long",
	} {
		if _, err := Parse(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
