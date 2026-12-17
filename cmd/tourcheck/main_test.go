package main

import (
	"slices"
	"testing"
)

func TestEnvironment(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "from-parent")
	t.Setenv("PVTR_VARS_TOKEN", "ambient")
	tests := []struct {
		name         string
		pass, values []string
		mapToken     bool
		want         []string
		wantErr      bool
	}{
		{name: "default"},
		{name: "pass token only", pass: []string{"GITHUB_TOKEN"}, want: []string{"GITHUB_TOKEN=from-parent"}},
		{name: "map without passing raw name", mapToken: true, want: []string{"PVTR_VARS_TOKEN=from-parent"}},
		{name: "explicit value overrides inherited", pass: []string{"GITHUB_TOKEN"}, values: []string{"GITHUB_TOKEN=custom=value"}, mapToken: true, want: []string{"GITHUB_TOKEN=custom=value", "PVTR_VARS_TOKEN=custom=value"}},
		{name: "cannot replace HOME", values: []string{"HOME=/bad"}, wantErr: true},
		{name: "must set a value", values: []string{"MISSING_EQUALS"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, err := environment(tt.pass, tt.values, tt.mapToken)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error %v", err)
			}
			if tt.wantErr {
				return
			}
			env = slices.DeleteFunc(env, func(entry string) bool { return len(entry) >= 5 && entry[:5] == "PATH=" })
			slices.Sort(env)
			if !slices.Equal(env, tt.want) {
				t.Fatalf("got %v, want %v", env, tt.want)
			}
		})
	}
}
