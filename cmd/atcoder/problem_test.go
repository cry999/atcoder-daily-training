package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestPagerArgv(t *testing.T) {
	found := func(string) (string, error) { return "/usr/bin/less", nil }
	missing := func(string) (string, error) { return "", errors.New("not found") }
	cases := []struct {
		env  string
		look func(string) (string, error)
		want []string
	}{
		{"bat --plain", missing, []string{"bat", "--plain"}},
		{"", found, []string{"less", "-R"}},
		{"  ", missing, nil},
	}
	for _, c := range cases {
		if got := pagerArgv(c.env, c.look); !reflect.DeepEqual(got, c.want) {
			t.Errorf("pagerArgv(%q) = %v, want %v", c.env, got, c.want)
		}
	}
}
