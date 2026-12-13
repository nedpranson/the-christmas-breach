package assert

import "fmt"

func True(condition bool, msgAndArgs ...any) {
	if condition {
		return
	}

	message := "condition is false"
	if len(msgAndArgs) > 0 {
		message = format(msgAndArgs...)
	}

	panic("assert: " + message)
}

func Equal[T comparable](expected, actual T, msgAndArgs ...any) {
	if expected == actual {
		return
	}

	message := fmt.Sprintf("expected %v, got %v", expected, actual)
	if len(msgAndArgs) > 0 {
		message = format(msgAndArgs...)
	}

	panic("assert: " + message)
}

func InBounds(start, length, size int, msgAndArgs ...any) {
	if start >= 0 && length >= 0 && size >= 0 && start <= size-length {
		return
	}

	message := fmt.Sprintf("range start=%d length=%d does not fit size %d", start, length, size)
	if len(msgAndArgs) > 0 {
		message = format(msgAndArgs...)
	}

	panic("assert: " + message)
}

func NoError(err error, msgAndArgs ...any) {
	if err == nil {
		return
	}

	message := "unexpected error"
	if len(msgAndArgs) > 0 {
		message = format(msgAndArgs...)
	}

	panic(fmt.Sprintf("assert: %s: %v", message, err))
}

func format(msgAndArgs ...any) string {
	if len(msgAndArgs) == 1 {
		return fmt.Sprint(msgAndArgs[0])
	}

	format, ok := msgAndArgs[0].(string)
	if !ok {
		return fmt.Sprint(msgAndArgs...)
	}

	return fmt.Sprintf(format, msgAndArgs[1:]...)
}
