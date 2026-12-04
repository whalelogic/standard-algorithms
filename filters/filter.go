package filters

// FilterInPlace retains matching strings in the original backing array and
// returns the shortened slice.
func FilterInPlace(s []string, filter func(string) bool) []string {
	j := 0
	for _, v := range s {
		if filter(v) {
			s[j] = v
			j++
		}
	}
	s = s[:j]
	clear(s[j:cap(s)])
	return s
}

// Filter returns a new slice containing the strings accepted by filter.
func Filter(s []string, filter func(string) bool) []string {
	result := make([]string, 0, len(s))
	for _, v := range s {
		if filter(v) {
			result = append(result, v)
		}
	}
	return result
}
