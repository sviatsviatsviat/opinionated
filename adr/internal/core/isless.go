package core

func isLess(v, other semver) bool {
	for i := range v.numbers {
		if v.numbers[i] != other.numbers[i] {
			return numberLess(v.numbers[i], other.numbers[i])
		}
	}
	switch {
	case len(v.pre) == 0:
		return false
	case len(other.pre) == 0:
		return true
	}
	for i := range min(len(v.pre), len(other.pre)) {
		if v.pre[i] != other.pre[i] {
			return identifierLess(v.pre[i], other.pre[i])
		}
	}
	return len(v.pre) < len(other.pre)
}

func numberLess(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}

func identifierLess(a, b string) bool {
	switch aNumber, bNumber := isDigits(a), isDigits(b); {
	case aNumber && bNumber:
		return numberLess(a, b)
	case aNumber != bNumber:
		return aNumber
	}
	return a < b
}
