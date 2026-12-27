package shop

// LabelName returns the name as it fits on a parcel label of the given width.
func LabelName(name string, width int) string {
	if len(name) <= width {
		return name
	}
	return name[:width]
}
