//go:build !linux

package remote

import (
	"errors"
	"net"
)

func peer(*net.UnixConn) (uid, pid int, err error) { return 0, 0, errors.ErrUnsupported }

func parent(int) (int, error) { return 0, errors.ErrUnsupported }
