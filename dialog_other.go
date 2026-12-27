//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
)

func chooseFolder() (string, error) { return "", errors.ErrUnsupported }

func tell(text string) { fmt.Fprintln(os.Stderr, text) }
