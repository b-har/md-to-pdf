package main

import "testing"

func TestParseArgs(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		action action
		path   string
		fail   bool
	}{
		{name: "none", action: actionHint},
		{name: "short help", args: []string{"-h"}, action: actionHelp},
		{name: "long help", args: []string{"--help"}, action: actionHelp},
		{name: "help one dash", args: []string{"-help"}, action: actionHelp},
		{name: "license", args: []string{"--license"}, action: actionLicense},
		{name: "license one dash", args: []string{"-license"}, action: actionLicense},
		{name: "file", args: []string{"notes.md"}, action: actionConvert, path: "notes.md"},
		{name: "two files", args: []string{"a.md", "b.md"}, fail: true},
		{name: "unknown", args: []string{"--nope"}, fail: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, path, err := parseArgs(tc.args)
			if tc.fail {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.action || path != tc.path {
				t.Fatalf("got action %d path %q", got, path)
			}
		})
	}
}
