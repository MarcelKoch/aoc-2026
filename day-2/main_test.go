package main

import (
	"errors"
	"fmt"
	"testing"
)

func Test_distanceSimple(t *testing.T) {
	var tests = []struct {
		instructions []byte
		exp          int
	}{
		{[]byte("roygbv"), 11},
		{[]byte("vbgyor"), 30},
		{[]byte("vvvvvv"), 35},
	}
	for _, test := range tests {
		testname := fmt.Sprintf("%s", test.instructions)
		t.Run(testname, func(t *testing.T) {
			ans := distance(test.instructions)
			if ans != test.exp {
				t.Errorf("Expected %d, got %d", test.exp, ans)
			}
		})
	}
}

func Test_nextWaypoint(t *testing.T) {
	tests := []struct {
		pos  int
		w    byte
		want int
		err  error
	}{
		{0, 'y', 2, nil},
		{0, 'r', 6, nil},
		{2, 'b', 2, nil},
		{4, 'r', 2, nil},
		{-1, 'r', 2, ErrPos},
		{6, 'r', 2, ErrPos},
	}
	for _, tt := range tests {
		testname := fmt.Sprintf("%d-%s", tt.pos, string(tt.w))
		t.Run(testname, func(t *testing.T) {
			got, err := nextWaypoint(tt.pos, tt.w)
			if !errors.Is(err, tt.err) {
				t.Errorf("nextWaypoint() error %v, want %v", err, tt.err)
			} else if err == nil && got != tt.want {
				t.Errorf("nextWaypoint() = %v, want %v", got, tt.want)
			}
		})
	}
}
