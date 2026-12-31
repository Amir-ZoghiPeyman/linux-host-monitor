//go:build !unix

package metrics

import "errors"

func statFS(string) (uint64, uint64, error) {
	return 0, 0, errors.ErrUnsupported
}
