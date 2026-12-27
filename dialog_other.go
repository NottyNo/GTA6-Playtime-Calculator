//go:build !windows

package main

import "errors"

func chooseFolder() (string, error) { return "", errors.ErrUnsupported }
