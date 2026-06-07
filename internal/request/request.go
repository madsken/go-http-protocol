// Package request: for parsing HTTP requests
package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	reqState    requestState
}

type RequestLine struct {
	HTTPVersion   string
	RequestTarget string
	Method        string
}

type requestState int

const (
	Initialised requestState = iota
	Done
)

const (
	crlf       = "\r\n"
	bufferSize = 8 // TODO: small for testing purposes for now, make bigger later
)

func RequestFromReader(reader io.Reader) (*Request, error) {
	buffer := make([]byte, bufferSize, bufferSize)
	readToIndex := 0
	request := &Request{
		reqState: Initialised,
	}

	for request.reqState != Done {
		// If we are not done reading/parsing, but buffer is filled -> make it bigger
		if readToIndex >= len(buffer) {
			newBuffer := make([]byte, len(buffer)*2)
			copy(newBuffer, buffer)
			buffer = newBuffer
		}

		numBytesRead, err := reader.Read(buffer[readToIndex:])
		if err != nil {
			// No more bytes to read
			if errors.Is(err, io.EOF) {
				request.reqState = Done
				break
			}
			return nil, err
		}
		readToIndex += numBytesRead

		numBytesParsed, err := request.parse(buffer[:readToIndex])
		if err != nil {
			return nil, err
		}

		copy(buffer, buffer[numBytesParsed:])
		readToIndex -= numBytesParsed
	}

	return request, nil
}

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, []byte(crlf))
	if idx == -1 {
		// Did not contain CRLF, some of the line is missing
		return nil, 0, nil
	}

	requestLineString := string(b[:idx])
	requestLine, err := requestLineFromString(requestLineString)
	if err != nil {
		return nil, 0, err
	}
	// +2 because of CRLF
	return requestLine, idx + 2, nil
}

func (r *Request) parse(data []byte) (int, error) {
	switch r.reqState {
	case Initialised:
		requestLine, lenBytes, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if lenBytes == 0 {
			return 0, nil
		}

		r.RequestLine = *requestLine
		r.reqState = Done

		return lenBytes, nil
	case Done:
		return 0, fmt.Errorf("error: trying to parse data in done state")
	default:
		return 0, fmt.Errorf("error: unknown state")
	}
}

func requestLineFromString(str string) (*RequestLine, error) {
	parts := strings.Split(str, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("request line had %d fields, expected 3", len(parts))
	}

	method := parts[0]
	for _, c := range method {
		if c < 'A' || c > 'Z' {
			return nil, fmt.Errorf("invalid method: %s", method)
		}
	}

	target := parts[1]

	versionParts := strings.Split(parts[2], "/")
	if len(versionParts) != 2 {
		return nil, fmt.Errorf("invalid http version: %s", str)
	}

	httpPart, version := versionParts[0], versionParts[1]

	if httpPart != "HTTP" {
		return nil, fmt.Errorf("invalid HTTP version: %s", httpPart)
	}
	if version != "1.1" {
		return nil, fmt.Errorf("invalid HTTP version: %s", version)
	}

	return &RequestLine{
		Method:        method,
		HTTPVersion:   version,
		RequestTarget: target,
	}, nil
}
