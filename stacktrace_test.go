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

package stacktrace_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/gbl08ma/stacktrace"
)

func TestMessage(t *testing.T) {
	err := startDoing()
	err = PublicObj{}.DoPublic(err)
	err = PublicObj{}.doPrivate(err)
	err = privateObj{}.DoPublic(err)
	err = privateObj{}.doPrivate(err)
	err = (&ptrObj{}).doPtr(err)
	err = doClosure(err)

	expected := strings.Join([]string{
		"so closed",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:52 (doClosure.func1) ---",
		"Caused by: pointedly",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:47 (ptrObj.doPtr) ---",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:43 (privateObj.doPrivate) ---",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:39 (privateObj.DoPublic) ---",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:35 (PublicObj.doPrivate) ---",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:31 (PublicObj.DoPublic) ---",
		"Caused by: failed to start doing",
		" --- at github.com/gbl08ma/stacktrace/functions_for_test.go:27 (startDoing) ---",
	}, "\n")
	stacktrace.DefaultFormat = stacktrace.FormatFull
	assert.Equal(t, expected, err.Error())
	assert.Equal(t, expected, fmt.Sprint(err))
}

func TestPropagate(t *testing.T) {
	origErr := errors.New("root cause")

	err := stacktrace.Propagate(origErr, "message")
	assert.NotNil(t, err)
	assert.True(t, errors.Is(err, err))
	assert.Contains(t, err.Error(), "message")

	err = stacktrace.Propagate(origErr)
	assert.NotNil(t, err)
	assert.True(t, errors.Is(err, origErr))
	assert.NotContains(t, err.Error(), "message")

	f2 := func(v int, err error) (int, error) {
		return v, err
	}

	ret, err := stacktrace.Propagate2(f2(123, nil))
	assert.Nil(t, err)
	assert.Equal(t, 123, ret)

	ret, err = stacktrace.Propagate2(f2(123, origErr))
	assert.NotNil(t, err)
	assert.Equal(t, 123, ret)
	assert.True(t, errors.Is(err, origErr))
	assert.NotContains(t, err.Error(), "message")

	ret, err = f2(123, origErr)
	ret, err = stacktrace.Propagate2(ret, err, "message %d", 456)
	assert.NotNil(t, err)
	assert.Equal(t, 123, ret)
	assert.True(t, errors.Is(err, origErr))
	assert.Contains(t, err.Error(), "message 456")

	ret1, ret2, err := stacktrace.Propagate3(123, 456, origErr, 789, "abc", 10)
	assert.NotNil(t, err)
	assert.Equal(t, 123, ret1)
	assert.Equal(t, 456, ret2)
	assert.True(t, errors.Is(err, origErr))
	assert.Contains(t, err.Error(), "789 abc 10")
}

func TestPropagateNil(t *testing.T) {
	var err error

	err = stacktrace.Propagate(err, "")
	assert.Nil(t, err)
}

func TestGo113Unwrap(t *testing.T) {
	rootCause := errors.New("root cause")
	err := stacktrace.Propagate(rootCause, "")
	err = stacktrace.Propagate(err, "")
	assert.True(t, errors.Is(err, rootCause))
}
