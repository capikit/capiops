package project

import (
	"reflect"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestOutline(t *testing.T) {
	var task Task
	if err := yaml.Unmarshal([]byte(`name: site
steps:
  - package: { name: [curl, vim], state: installed }
  - name: page
    if: test -d /srv
    for: x in [a, b]
    file:
      path: /srv/${{ x }}
      content: hi
  - run: |
      uptime
      id
    if_changed: page
    save_as: up
    time_limit: 10m
`), &task); err != nil {
		t.Fatal(err)
	}
	want := []Outline{
		{Module: "package", About: "curl, vim", State: "installed", Line: 3},
		{Name: "page", Module: "file", About: "/srv/${{ x }}", If: "test -d /srv", For: "x in [a, b]", Line: 4},
		{Module: "run", About: "uptime …", IfChanged: List{"page"}, SaveAs: "up", TimeLimit: "10m", Line: 10},
	}
	if got := task.Outline(); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
