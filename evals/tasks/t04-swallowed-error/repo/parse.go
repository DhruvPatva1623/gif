package parse

import "strconv"

// Parse converts s to an int.
func Parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, nil // BUG: error swallowed
	}
	return n, nil
}
