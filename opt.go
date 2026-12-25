package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Grep].
type Option = gloo.Option[Settings]

// grepIgnoreCaseFlag enables case-insensitive matching (-i).
type grepIgnoreCaseFlag bool

const (
	GrepIgnoreCase   grepIgnoreCaseFlag = true
	GrepNoIgnoreCase grepIgnoreCaseFlag = false
)

// grepInvertFlag prints non-matching lines instead of matching ones (-v).
type grepInvertFlag bool

const (
	GrepInvert   grepInvertFlag = true
	GrepNoInvert grepInvertFlag = false
)

// grepWholeLineFlag matches only when the entire line equals the pattern (-x).
type grepWholeLineFlag bool

const (
	GrepWholeLine   grepWholeLineFlag = true
	GrepNoWholeLine grepWholeLineFlag = false
)

// grepExtendedFlag interprets the pattern as an extended regular expression (-E).
type grepExtendedFlag bool

const (
	GrepExtended   grepExtendedFlag = true
	GrepNoExtended grepExtendedFlag = false
)

// grepWordFlag matches the pattern only at word boundaries (-w).
type grepWordFlag bool

const (
	GrepWord   grepWordFlag = true
	GrepNoWord grepWordFlag = false
)

// grepLineNumbersFlag prefixes each emitted line with its 1-based line number (-n).
type grepLineNumbersFlag bool

const (
	GrepLineNumbers   grepLineNumbersFlag = true
	GrepNoLineNumbers grepLineNumbersFlag = false
)

// grepCountFlag emits the count of matching lines instead of the lines (-c).
type grepCountFlag bool

const (
	GrepCount   grepCountFlag = true
	GrepNoCount grepCountFlag = false
)

// Settings is what the options of one [Grep] call select.
type Settings struct {
	ignoreCaseEnabled  grepIgnoreCaseFlag
	invertEnabled      grepInvertFlag
	wholeLineEnabled   grepWholeLineFlag
	extendedEnabled    grepExtendedFlag
	wordEnabled        grepWordFlag
	lineNumbersEnabled grepLineNumbersFlag
	countEnabled       grepCountFlag
}

// Configure returns the settings with v in effect.
func (v grepIgnoreCaseFlag) Configure(s Settings) Settings { s.ignoreCaseEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepInvertFlag) Configure(s Settings) Settings { s.invertEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepWholeLineFlag) Configure(s Settings) Settings { s.wholeLineEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepExtendedFlag) Configure(s Settings) Settings { s.extendedEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepWordFlag) Configure(s Settings) Settings { s.wordEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepLineNumbersFlag) Configure(s Settings) Settings { s.lineNumbersEnabled = v; return s }

// Configure returns the settings with v in effect.
func (v grepCountFlag) Configure(s Settings) Settings { s.countEnabled = v; return s }
