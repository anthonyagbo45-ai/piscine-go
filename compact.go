package piscine

func Compact(ptr *[]string) int {
	var w [] string
	for _, tony := range *ptr {
		if tony != "" {
			w = append (w, tony)
		}
		*ptr = w
	}
	return len (w
}
