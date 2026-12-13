package main

import (
	"errors"
)

var (
	ErrNoNetworkInterface = errors.New("could not find any network interfaces connected")
)
