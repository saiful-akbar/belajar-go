#!/bin/bash

set -e

gofmt -w main.go
gofmt -w fundamentals/array.go
gofmt -w fundamentals/control_flow.go
gofmt -w fundamentals/looping.go
gofmt -w fundamentals/operator_aritmatika.go
gofmt -w fundamentals/slice_access_and_update.go
gofmt -w fundamentals/slice_append.go
gofmt -w fundamentals/slice.go
gofmt -w fundamentals/variable.go
gofmt -w fundamentals/slice_remove.go