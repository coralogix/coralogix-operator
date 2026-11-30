package generator

import "io"

// The notes of a run name the kinds that have no manifest. Tests run many generations and read
// none of them.
func init() { notesWriter = io.Discard }
