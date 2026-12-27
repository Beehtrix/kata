package cli

import (
	"context"
	"fmt"
	"io"
	"os"
)

type warningWriterKey struct{}

// WithWarningWriter returns a context whose non-fatal CLI warnings go to w.
// The root command stores cmd.ErrOrStderr() there, so the real CLI writes to
// stderr and tests that call cmd.SetErr capture warnings too.
func WithWarningWriter(ctx context.Context, w io.Writer) context.Context {
	if w == nil {
		return ctx
	}
	return context.WithValue(ctx, warningWriterKey{}, w)
}

// Warnf writes one non-fatal warning to the warning writer of ctx. Use it when
// a follow-up step fails but the command still shows its result.
func Warnf(ctx context.Context, format string, args ...any) {
	w, _ := ctx.Value(warningWriterKey{}).(io.Writer)
	if w == nil {
		w = os.Stderr
	}
	_, _ = fmt.Fprintf(w, "kata: warning: "+format+"\n", args...)
}
