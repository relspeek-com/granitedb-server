package dto

import (
	"fmt"
)

// CreationError reports an invalid DTO and the path to the invalid JSON value.
// Array indexes in Path are zero-based and use the form #index.
type CreationError struct {
	Path string
	Err  error
}

func (e *CreationError) Error() string {
	return fmt.Sprintf("%s: %v", e.Path, e.Err)
}

func (e *CreationError) Unwrap() error {
	return e.Err
}

func NewCreationError(path, format string, args ...any) error {
	return &CreationError{Path: path, Err: fmt.Errorf(format, args...)}
}

// CErrAt prefixes a DTO path to an error returned by Create.
func CErrAt(path string, err error) error {
	if err == nil {
		return nil
	}

	if createErr, ok := err.(*CreationError); ok {
		return &CreationError{Path: path + createErr.Path, Err: createErr.Err}
	}

	return &CreationError{Path: path, Err: err}
}

// SerializationError reports a value that cannot be represented by the DTOs.
type SerializationError struct {
	Path string
	Err  error
}

func (e *SerializationError) Error() string {
	return fmt.Sprintf("%s: %v", e.Path, e.Err)
}

func (e *SerializationError) Unwrap() error {
	return e.Err
}

func NewSerializationError(path, format string, args ...any) error {
	return &SerializationError{Path: path, Err: fmt.Errorf(format, args...)}
}

// SErrAt prefixes a DTO path to an error returned by a Serialize function.
func SErrAt(path string, err error) error {
	if err == nil {
		return nil
	}

	if serializeErr, ok := err.(*SerializationError); ok {
		return &SerializationError{Path: path + serializeErr.Path, Err: serializeErr.Err}
	}

	return &SerializationError{Path: path, Err: err}
}
