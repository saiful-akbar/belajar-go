#!/bin/bash

set -e

gofmt -w main.go
gofmt -w control_flow.go
gofmt -w operator_aritmatika.go
gofmt -w variable.go
gofmt -w looping.go
gofmt -w array.go
gofmt -w slices.go