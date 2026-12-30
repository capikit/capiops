package project

import (
	"errors"
	"regexp"
	"strings"
)

var (
	yamlLine    = regexp.MustCompile(`\bline (\d+): `)
	yamlUnknown = regexp.MustCompile(`(?s)field (\S+) not found in type (struct \{.*?" \}|\S+)`)
	yamlShape   = regexp.MustCompile(`did not find expected [^\n]*|found character that cannot start any token|mapping values are not allowed in this context|could not find expected ':'`)
	yamlQuotes  = regexp.MustCompile(`did not find expected ',' or '[}\]]'`)
)

// plain turns an error of the YAML library into something for who wrote the
// file, not for who wrote this program.
func plain(err error) error {
	s := strings.TrimPrefix(err.Error(), "yaml: ")
	s = strings.TrimPrefix(s, "unmarshal errors:\n  ")
	s = yamlUnknown.ReplaceAllString(s, `unknown option "$1"`)
	s = yamlQuotes.ReplaceAllString(s, `something was not closed or separated; if there is a $${{ ... }} inside { }, put quotes around it`)
	s = yamlShape.ReplaceAllString(s, `invalid YAML near here: check the indentation, the colons and the quotes`)
	s = yamlLine.ReplaceAllString(s, "line $1: ")
	s = yamlTwice.ReplaceAllString(s, `$1 appears twice`)
	s = yamlBool.ReplaceAllString(s, `"$1": use true or false`)
	return errors.New(s)
}

var (
	ofPiece   = regexp.MustCompile(`^line \d+: `)
	yamlTwice = regexp.MustCompile(`mapping key ("[^"]*") already defined at line \d+`)
	yamlBool  = regexp.MustCompile("cannot unmarshal !!\\w+ `([^`]*)` into bool")
)
