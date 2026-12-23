package shell

import (
	"slices"
)

// --- Find

// find moves to the next (back: previous) match of text in a document and returns where it is
// among all matches; with here a match at the cursor counts.
func (h *nativeHost) find(d *nativeDoc, text string, o FindOptions, back, here bool) FindResult {
	if text == "" {
		d.ed.SetCursor(d.ed.Cur, false)
		d.ed.Refresh()
		return FindResult{}
	}
	all := d.ed.Buf.Search(text, o)
	if len(all) == 0 {
		return FindResult{}
	}
	from := d.ed.Cur
	if d.ed.HasSelection() {
		from = d.ed.Selection().Start
	}
	pick := -1
	switch {
	case back:
		for i := len(all) - 1; i >= 0; i-- {
			if all[i].Start.Less(from) {
				pick = i
				break
			}
		}
		if pick < 0 {
			pick = len(all) - 1
		}
	default:
		for i, r := range all {
			if here && !r.Start.Less(from) || !here && from.Less(r.Start) {
				pick = i
				break
			}
		}
		if pick < 0 {
			pick = 0
		}
	}
	d.ed.Select(all[pick])
	d.ed.Reveal(all[pick].Start)
	d.ed.Select(all[pick])
	d.ed.Refresh()
	return FindResult{Current: pick + 1, Total: len(all)}
}

// replace replaces the selected match and moves to the next.
func (h *nativeHost) replace(d *nativeDoc, text, with string, o FindOptions) FindResult {
	all := d.ed.Buf.Search(text, o)
	if d.ed.HasSelection() && slices.Contains(all, d.ed.Selection()) {
		d.ed.Paste(with)
		h.edited(d)
	}
	return h.find(d, text, o, false, true)
}

// replaceAll replaces every match, as one undo step.
func (h *nativeHost) replaceAll(d *nativeDoc, text, with string, o FindOptions) int {
	n := d.ed.Buf.ReplaceAll(text, with, o)
	if n > 0 {
		d.ed.Fix()
		h.edited(d)
		d.ed.Refresh()
	}
	return n
}
