package shop

// LabelName returns the name as it fits on a parcel label of the given width.
func LabelName(name string, width int) string {
	return cut(name, width)
}

func cut(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	return string(r[:width])
}
