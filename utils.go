package main

func StrNCompare(str, prefix string, n int) bool {
	if n < 0 || len(str) < n || len(prefix) < n {
		return false
	}

	if str[:n] != prefix[:n] {
		return false
	}

	if len(str) == n {
		return true
	}

	switch str[n] {
	case ' ', '\t', 'n', '\r':
		return true
	default:
		return false
	}
}
