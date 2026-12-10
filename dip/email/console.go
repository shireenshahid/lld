package email

import (
	"fmt"
	"io"
)

// Console writes emails to w instead of sending them. Handy for local runs.
type Console struct {
	W io.Writer
}

func (c Console) Send(to, subject, body string) error {
	_, err := fmt.Fprintf(c.W, "to: %s\nsubject: %s\n\n%s\n", to, subject, body)
	return err
}
