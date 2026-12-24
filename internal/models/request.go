package models

// Request is a pass-through API call.
type Request struct {
	Product string
	Method  string // GET, POST, PUT or DELETE
	Path    string
	Params  map[string]string
	Filter  string // optional jq expression applied to the response data
}

// Result is a (possibly filtered and capped) API answer.
type Result struct {
	Output     string
	Truncated  bool
	InputItems int // length of the upstream data when it is a JSON array, else -1
}
