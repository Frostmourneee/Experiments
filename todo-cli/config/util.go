package config

import (
	"fmt"
	"strconv"
)

func toInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func Sptr[T any](v *T) string {
	if v == nil {
		return "<nil>"
	}

	return fmt.Sprint(*v)
}

func (cfg Config) String() string {
	return fmt.Sprintf(
		"Config action=%s text=%s, id=%v, id2=%v, ids=%v\n",
		cfg.Action,
		Sptr(cfg.Text),
		Sptr(cfg.Id1),
		Sptr(cfg.Id2),
		cfg.Ids,
	)
}
