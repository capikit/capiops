package project

import (
	"fmt"
	"strings"
	"testing"
)

func TestTurns(t *testing.T) {
	for text, want := range map[string]string{
		"2": "[2 2 1]", "[1, all]": "[1 4]", "[1, 2]": "[1 2 2]", "all": "[5]", "9": "[5]", "[]": "[5]", "[1, 9, 1]": "[1 4]",
		"0": "", "-1": "", "x": "", "[all, 1]": "", "50%": "", "1.5": "",
	} {
		all, err := parseTasks("tasks/t.yaml", []byte("- name: t\n  batches: "+text+"\n  steps: [{run: x}]\n"))
		if want == "" {
			if err == nil || !strings.Contains(err.Error(), "line 2: batches") {
				t.Errorf("%s: %v", text, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", text, err)
			continue
		}
		if got, err := all[0].Turns(5); err != nil || fmt.Sprint(got) != want {
			t.Errorf("%s: %v %v", text, got, err)
		}
	}
}
