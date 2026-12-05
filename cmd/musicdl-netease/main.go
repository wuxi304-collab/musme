package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		writeError(os.Stdout, err)
	}
}

func run(in io.Reader, out io.Writer) error {
	req, err := decodeRequest(in)
	if err != nil {
		return err
	}
	a := newAdapter(req.Cookie)
	resp, err := a.handle(req)
	if err != nil {
		var failure *callFailure
		code := "unavailable"
		if errors.As(err, &failure) && failure.code != "" {
			code = failure.code
		}
		resp = Response{Error: &CallError{Code: code, Message: safeProviderMessage(err)}}
	}
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(resp); err != nil {
		return err
	}
	return nil
}

func writeError(out io.Writer, err error) {
	resp := Response{Error: &CallError{Code: "unavailable", Message: safeProviderMessage(err)}}
	_ = json.NewEncoder(out).Encode(resp)
}
