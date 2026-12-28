//go:build !windows

package main

import "heomay/internal/telex"

func alone() bool { return true }

func listen(*telex.Keys) {}
