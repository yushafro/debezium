package flagutil

import "strings"

type ListFlagValue []string

func (l *ListFlagValue) String() string {
	return strings.Join(*l, ",")
}

func (l *ListFlagValue) Set(value string) error {
	*l = append(*l, value)

	return nil
}
