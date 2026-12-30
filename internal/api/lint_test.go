package api

import (
	"net/http"
	"testing"

	"github.com/capikit/capiops/internal/project"
)

func TestLintOnlySomeFiles(t *testing.T) {
	c := client(t, newProject(t), "")
	lint := func(query string) (out []project.Problem, err error) {
		return out, c.Do(t.Context(), http.MethodGet, "/lint"+query, nil, &out)
	}
	if all, err := lint(""); err != nil || len(all) == 0 {
		t.Fatalf("%v %v", all, err)
	}
	if one, err := lint("?file=tasks/errado.yaml"); err != nil || len(one) == 0 {
		t.Errorf("%v %v", one, err)
	}
	if none, err := lint("?file=hosts.yaml&file=tasks/lento.yaml"); err != nil || len(none) != 0 {
		t.Errorf("%v %v", none, err)
	}
	if _, err := lint("?file=../p/hosts.yaml"); code(err) != "invalid" {
		t.Errorf("a file that is not of the project: %v", err)
	}
}
