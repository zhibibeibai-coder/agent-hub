package vault

import (
	"fmt"
	"strings"
)

type Ref struct {
	Scope string `json:"scope"`
	Name  string `json:"name"`
}

func ParseRef(value string) (Ref, error) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "vault://") {
		return Ref{}, fmt.Errorf("vault ref must start with vault://")
	}
	parts := strings.Split(strings.TrimPrefix(value, "vault://"), "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return Ref{}, fmt.Errorf("vault ref must be vault://<scope>/<name>")
	}
	ref := Ref{Scope: safePart(parts[0]), Name: safePart(parts[1])}
	if ref.Scope == "" || ref.Name == "" {
		return Ref{}, fmt.Errorf("vault ref contains no usable scope or name")
	}
	return ref, nil
}

func NewRef(scope, name string) (Ref, error) {
	ref := Ref{Scope: safePart(scope), Name: safePart(name)}
	if ref.Scope == "" || ref.Name == "" {
		return Ref{}, fmt.Errorf("vault ref requires scope and name")
	}
	return ref, nil
}

func (r Ref) String() string {
	return "vault://" + r.Scope + "/" + r.Name
}

func (r Ref) MatchesScope(scope string) bool {
	return r.Scope == safePart(scope)
}

func safePart(value string) string {
	value = strings.Join(strings.Fields(value), "_")
	value = strings.ReplaceAll(value, "|", "_")
	value = strings.ReplaceAll(value, "/", "_")
	return strings.TrimSpace(value)
}
