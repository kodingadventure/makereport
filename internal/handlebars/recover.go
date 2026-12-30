package handlebars

import (
	"runtime/debug"

	"github.com/aymerick/raymond"
)

// PanicError reports a template that made raymond or a helper panic. Its
// message is for the template author; Value and Stack are for the log only.
type PanicError struct {
	Value interface{}
	Stack []byte
}

func (e *PanicError) Error() string {
	return "the template could not be rendered: a helper or expression in it is used in a way that does not work " +
		"(for example a block helper without the #)"
}

// Exec is tpl.Exec for templates from untrusted callers: it returns a
// *PanicError where raymond lets a runtime error or a non-error panic through.
func Exec(tpl *raymond.Template, ctx interface{}) (result string, err error) {
	defer recoverPanic(&err)
	return tpl.Exec(ctx)
}

func recoverPanic(errp *error) {
	if v := recover(); v != nil {
		*errp = &PanicError{Value: v, Stack: debug.Stack()}
	}
}
