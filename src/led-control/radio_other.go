//go:build !windows && !linux

// LED Control – no Bluetooth backend on this system (macOS needs a cgo build); --demo still works.
package main

import (
	"context"
	"errors"
)

type noRadio struct{}

func newRadio() Radio { return noRadio{} }

var errNoBT = errors.New("Bluetooth is only supported on Windows and Linux in this build")

func (noRadio) Enable() error                                           { return errNoBT }
func (noRadio) Scan(context.Context, func(Seen)) error                  { return errNoBT }
func (noRadio) Connect(context.Context, string, []uint16) (Link, error) { return nil, errNoBT }
