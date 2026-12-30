package project

import (
	"strings"
	"testing"
)

func TestErrorsArePlain(t *testing.T) {
	for file, want := range map[string]string{
		"hosts: {a: {adress: x}}":  `unknown option "adress"`,
		"defaults: {address: x}":   `line 1: unknown option "address"`,
		"hosts:\n  a: {key: ${x}}": "put quotes around",
		"hosts:\n  a: x: y":        "line 2: invalid YAML",
		"hosts:\n  a: {} [":        "invalid YAML",
	} {
		_, err := Load(write(t, map[string]string{HostsFile: file}))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", file, err)
		}
	}
	_, err := build(t, "steps:\n  - file: {content: x, para: /x, state: present}", nil)
	if err == nil || !strings.HasSuffix(err.Error(), `line 2 (file): unknown option "para"`) {
		t.Errorf("%v", err)
	}
}
