package httpx

// ValidationError holds a machine-readable code alongside a human-readable message
type ValidationError struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
	Status    int
	Err       error
}

func (e ValidationError) Error() string {
	return e.Message
}

// ValidationProblems encapsulates the slice of errors
type ValidationProblems []ValidationError

func (p *ValidationProblems) Add(code, message string) {
	*p = append(*p, ValidationError{
		ErrorCode: code,
		Message:   message,
	})
}

func (p *ValidationProblems) HasErrors() bool {
	return len(*p) != 0
}
