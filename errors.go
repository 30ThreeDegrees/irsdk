package irsdk

import "errors"

var (
	ErrNotConnected    = errors.New("irsdk: not connected to sim")
	ErrVarNotFound     = errors.New("irsdk: variable not found")
	ErrVarTypeMismatch = errors.New("irsdk: variable type mismatch")
	ErrSimNotRunning   = errors.New("irsdk: sim is not running")
)
