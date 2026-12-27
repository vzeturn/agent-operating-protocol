package shop

// LabelName returns the name as it fits on a parcel label of the given width.
func LabelName(name string, width int) string {
	r := []rune(name)
	if len(r) <= width {
		return name
	}
	return string(r[:width])
}
