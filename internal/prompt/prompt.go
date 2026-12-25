package prompt

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Reader struct {
	in  *bufio.Reader
	out io.Writer
}

func New(in io.Reader, out io.Writer) *Reader { return &Reader{in: bufio.NewReader(in), out: out} }
func (r *Reader) Ask(label, fallback string) (string, error) {
	if fallback != "" {
		fmt.Fprintf(r.out, "%s [%s]: ", label, fallback)
	} else {
		fmt.Fprintf(r.out, "%s: ", label)
	}
	line, err := r.in.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	value := strings.TrimSpace(line)
	if value == "" {
		value = fallback
	}
	return value, nil
}
func (r *Reader) Choose(label string, options []string, fallback string) (string, error) {
	fmt.Fprintf(r.out, "%s\n", label)
	for i, option := range options {
		fmt.Fprintf(r.out, "  %d) %s\n", i+1, option)
	}
	for {
		value, err := r.Ask("Choose a number", fallback)
		if err != nil {
			return "", err
		}
		for i, option := range options {
			if value == fmt.Sprint(i+1) || strings.EqualFold(value, option) {
				return option, nil
			}
		}
		fmt.Fprintf(r.out, "Please choose one of: %s\n", strings.Join(options, ", "))
	}
}
func (r *Reader) Confirm(label string, fallback bool) (bool, error) {
	def := "y/N"
	if fallback {
		def = "Y/n"
	}
	value, err := r.Ask(label+" ("+def+")", "")
	if err != nil {
		return false, err
	}
	if value == "" {
		return fallback, nil
	}
	switch strings.ToLower(value) {
	case "y", "yes":
		return true, nil
	case "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("please answer yes or no")
	}
}
