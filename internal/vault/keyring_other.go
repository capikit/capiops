//go:build !linux

package vault

import "errors"

func hold(string, []byte, int) error { return errors.ErrUnsupported }
func held(string, int) []byte        { return nil }
func drop(string)                    {}
