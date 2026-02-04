package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleHello(t *testing.T) {
	w := httptest.NewRecorder()

	handleHello(w, nil)

	desiredCode := http.StatusOK

	if w.Code != desiredCode {
		t.Errorf("Bad Response code, expected %v but got %v\nbody: %v\n", desiredCode, w.Code, w.Body.String())
	}

	expectedMessage := []byte("Hello World")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("Bad return body, expected %v but got %v", expectedMessage, w.Body.String())
	}

}

func TestHandleGoodbye(t *testing.T) {
	w := httptest.NewRecorder()

	handleGoodbye(w, nil)

	desiredCode := http.StatusOK

	if w.Code != desiredCode {
		t.Errorf("Bad Response code, expected %v but got %v\nbody: %v\n", desiredCode, w.Code, w.Body.String())
	}

	expectedMessage := []byte("Good Bye")
	if !bytes.Equal(expectedMessage, w.Body.Bytes()) {
		t.Errorf("Bad return body, expected %v but got %v", expectedMessage, w.Body.String())
	}

}
