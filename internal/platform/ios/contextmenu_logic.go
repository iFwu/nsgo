package ios

const (
	buttonPrimary   uint = 1 << 0 // UIEventButtonMaskPrimary
	buttonSecondary uint = 1 << 1 // UIEventButtonMaskSecondary
)

// A finger or Pencil with Control held has no button down.
func contextClick(buttons uint, control bool) bool {
	return buttons&buttonSecondary != 0 || buttons == buttonPrimary && control
}
