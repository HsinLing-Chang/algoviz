// Package trace defines the trace format: the JSON contract between
// the Go simulation core and the frontend player.
package trace

// FormatVersion is the current version of the trace format.
const FormatVersion = 1

// Step is a single event recorded during a simulation.
type Step struct {
	Type string `json:"type"`
	Data any    `json:"data"`
	Note string `json:"note"`
}

// Trace is the complete output of one simulation run.
type Trace struct {
	// 欄位的宣告順序就是 JSON 輸出的順序，請照草案的順序寫
	Algorithm string `json:"algorithm"`
	Version   int    `json:"version"`
	Input     any    `json:"input"`
	Steps     []Step `json:"steps"`
	Keyframes []any  `json:"keyframes"`
}

// New returns a trace for the given algorithm and input,
// ready for steps to be appended.
func New(algorithm string, input any) *Trace {
	return &Trace{
		Algorithm: algorithm,
		Version:   FormatVersion,
		Input:     input,
		Steps:     []Step{},
		Keyframes: []any{},
	}
}
