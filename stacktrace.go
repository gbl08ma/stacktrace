// Copyright 2026 gbl08ma
// Copyright 2016 Palantir Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package stacktrace

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
)

/*
CleanPath function is applied to file paths before adding them to a stacktrace.
By default, it is nil, which does nothing.
*/
var CleanPath func(path string) string = nil

/*
NewError is a drop-in replacement for fmt.Errorf that includes line number
information. The canonical call looks like this:

	if !IsOkay(arg) {
		return stacktrace.NewError("Expected %v to be okay", arg)
	}
*/
func NewError(msgAndVals ...any) error {
	return create(nil, msgAndVals...)
}

/*
Propagate wraps an error to include line number information. The msg and vals
arguments work like the ones for fmt.Errorf.

The message passed to Propagate should describe the action that failed,
resulting in the cause. The canonical call looks like this:

	result, err := process(arg)
	if err != nil {
		return nil, stacktrace.Propagate(err, "Failed to process %v", arg)
	}

To write the message, ask yourself "what does this call do?" What does
process(arg) do? It processes ${arg}, so the message is that we failed to
process ${arg}.

Pay attention that the message is not redundant with the one in err. If it is
not possible to add any useful contextual information beyond what is already
included in an error, msg can be an empty string:

	func Something() error {
		mutex.Lock()
		defer mutex.Unlock()

		err := reallySomething()
		return stacktrace.Propagate(err, "")
	}

If cause is nil, Propagate returns nil. This allows elision of some "if err !=
nil" checks.
*/
func Propagate(cause error, msgAndVals ...any) error {
	if cause == nil {
		// Allow calling Propagate without checking whether there is error
		return nil
	}
	return create(cause, msgAndVals...)
}

func Propagate2[T any](t T, cause error, msgAndVals ...any) (T, error) {
	if cause == nil {
		// Allow calling Propagate without checking whether there is error
		return t, nil
	}
	return t, create(cause, msgAndVals...)
}

func Propagate3[T1 any, T2 any](t1 T1, t2 T2, cause error, msgAndVals ...any) (T1, T2, error) {
	if cause == nil {
		// Allow calling Propagate without checking whether there is error
		return t1, t2, nil
	}
	return t1, t2, create(cause, msgAndVals...)
}

func Propagate4[T1 any, T2 any, T3 any](t1 T1, t2 T2, t3 T3, cause error, msgAndVals ...any) (T1, T2, T3, error) {
	if cause == nil {
		// Allow calling Propagate without checking whether there is error
		return t1, t2, t3, nil
	}
	return t1, t2, t3, create(cause, msgAndVals...)
}

func Propagate5[T1 any, T2 any, T3 any, T4 any](t1 T1, t2 T2, t3 T3, t4 T4, cause error, msgAndVals ...any) (T1, T2, T3, T4, error) {
	if cause == nil {
		// Allow calling Propagate without checking whether there is error
		return t1, t2, t3, t4, nil
	}
	return t1, t2, t3, t4, create(cause, msgAndVals...)
}

type stacktrace struct {
	message  string
	cause    error
	file     string
	function string
	line     int
}

func create(cause error, msgAndVals ...any) error {
	var msg string
	var vals []any
	if len(msgAndVals) == 0 {
		msg = ""
	} else if m, ok := msgAndVals[0].(string); ok {
		msg = m
		vals = msgAndVals[1:]
	} else {
		msg = strings.Join(slices.Repeat([]string{"%v"}, len(msgAndVals)), " ")
		vals = msgAndVals
	}

	err := &stacktrace{
		message: fmt.Sprintf(msg, vals...),
		cause:   cause,
	}

	// Caller of create is NewError or Propagate, so user's code is 2 up.
	pc, file, line, ok := runtime.Caller(2)
	if !ok {
		return err
	}
	if CleanPath != nil {
		file = CleanPath(file)
	}
	err.file, err.line = file, line

	f := runtime.FuncForPC(pc)
	if f == nil {
		return err
	}
	err.function = shortFuncName(f)

	return err
}

/* "FuncName" or "Receiver.MethodName" */
func shortFuncName(f *runtime.Func) string {
	// f.Name() is like one of these:
	// - "github.com/palantir/shield/package.FuncName"
	// - "github.com/palantir/shield/package.Receiver.MethodName"
	// - "github.com/palantir/shield/package.(*PtrReceiver).MethodName"
	longName := f.Name()

	withoutPath := longName[strings.LastIndex(longName, "/")+1:]
	withoutPackage := withoutPath[strings.Index(withoutPath, ".")+1:]

	shortName := withoutPackage
	shortName = strings.Replace(shortName, "(", "", 1)
	shortName = strings.Replace(shortName, "*", "", 1)
	shortName = strings.Replace(shortName, ")", "", 1)

	return shortName
}

func (st *stacktrace) Error() string {
	return fmt.Sprint(st)
}

// Unwrap implements Go 1.13 error unwrapping
func (st *stacktrace) Unwrap() error {
	if st.cause == nil {
		return errors.New(st.message)
	}
	return st.cause
}
