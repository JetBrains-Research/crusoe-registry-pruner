package pruner

import (
	"strconv"
)

func parseSizeBytes(size string) int64 {
	if size == "" {
		return 0
	}
	value, err := strconv.ParseInt(size, 10, 64)
	if err != nil {
		return 0
	}
	return max(0, value)
}
