package ios

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/field"
)

type inputState struct {
	field.State
	ending bool
}

// UIKit can clear the mark, insert the accepted text and ask about Return
// in one keyboard action. Keep the field composing until that action returns.
// An editor may replace the field's entire window as soon as it hears the end.
func (s *inputState) observe(text, marked string, sel *driver.TextRange) (queueEnd bool) {
	if marked != "" {
		s.ending = false
		s.Compose(true, marked, sel, nil, text)
	}
	s.Edited(text)
	if marked == "" && s.Composing() && !s.ending {
		s.ending = true
		return true
	}
	return false
}

func (s *inputState) finish(text string) (string, bool) {
	s.ending = false
	s.Edited(text)
	return s.Compose(false, "", nil, nil, text)
}

// A missed end notification must not keep a later, independent Return
// from the keymap. Publish the field's actual value before that key.
func (s *inputState) imeReturn(marked bool, finish func()) bool {
	if marked || s.ending {
		return true
	}
	if s.Composing() {
		finish()
	}
	return false
}
