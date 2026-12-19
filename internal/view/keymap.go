package view

import "strings"

// keycap is one key on the personal page's keyboard preview.
type keycap struct {
	Label string
	Kind  string // "" (plain), "blank", "hrm" (home row mod), "magic", "repeat"
}

// keyRows parses a half of the preview, one row per line. Tokens: "." is a
// blank key (shortcuts, tab, enter… not worth reading at this size), "~x" is
// x with a modifier on hold, "*" the Magic Sturdy magic key, "@" repeat.
func keyRows(spec string) [][]keycap {
	var rows [][]keycap
	for _, line := range strings.Split(strings.TrimSpace(spec), "\n") {
		var row []keycap
		for _, t := range strings.Fields(line) {
			switch {
			case t == ".":
				row = append(row, keycap{Kind: "blank"})
			case t == "*":
				row = append(row, keycap{Label: "★", Kind: "magic"})
			case t == "@":
				row = append(row, keycap{Label: "↻", Kind: "repeat"})
			case strings.HasPrefix(t, "~"):
				row = append(row, keycap{Label: t[1:], Kind: "hrm"})
			default:
				row = append(row, keycap{Label: t})
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// Magic Sturdy with home row mods on a ZSA Voyager (mirrors the QMK keymap).
// The last row of each half is its two thumb keys.
var (
	keymapLeft = keyRows(`
. . . . . .
. v m l c p
. ~s ~t ~r ~d y
. ~x k j ~g w
_ .`)
	keymapRight = keyRows(`
. . . . . .
b * u o q /
f ~n ~e ~a ~i -
z ~h , ~. ~' .
@ .`)
)
