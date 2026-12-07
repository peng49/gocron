package actions

type validationError struct {
	message string
}

func (e validationError) Error() string       { return e.message }
func (e validationError) UserMessage() string { return e.message }

func invalid(message string) error {
	return validationError{message: message}
}
