package domain

// UserError is a message written for the person; any other error stays in the log.
type UserError string

func (e UserError) Error() string { return string(e) }
