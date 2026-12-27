package log

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestPrintCaller(t *testing.T) {
	logger := NewLogger("print-caller")
	cases := []struct {
		name      string
		emit      func() string
		output    string
		namespace string
	}{
		{"package/Print", func() string {
			_, file, line, _ := runtime.Caller(0)
			Print("message", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message42", DefaultNamespace},
		{"package/Printf", func() string {
			_, file, line, _ := runtime.Caller(0)
			Printf("message%d", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message42", DefaultNamespace},
		{"package/Println", func() string {
			_, file, line, _ := runtime.Caller(0)
			Println("message", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message 42\n", DefaultNamespace},
		{"logger/Print", func() string {
			_, file, line, _ := runtime.Caller(0)
			logger.Print("message", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message42", "print-caller"},
		{"logger/Printf", func() string {
			_, file, line, _ := runtime.Caller(0)
			logger.Printf("message%d", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message42", "print-caller"},
		{"logger/Println", func() string {
			_, file, line, _ := runtime.Caller(0)
			logger.Println("message", 42)
			return fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
		}, "message 42\n", "print-caller"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client := CreateClient(test.namespace)
			t.Cleanup(func() { _ = client.Destroy() })
			wantFile := test.emit()
			entry, ok := getEntry(client, time.Second)
			if !ok {
				t.Fatal("timed out waiting for print entry")
			}
			if entry.File != wantFile {
				t.Errorf("File = %q, want %q", entry.File, wantFile)
			}
			if entry.Output != test.output || entry.Level != "INFO" || entry.Namespace != test.namespace {
				t.Errorf("unexpected entry: %+v", entry)
			}
		})
	}
	if logger.FileInfoDepth != 0 {
		t.Errorf("Print changed logger depth to %d", logger.FileInfoDepth)
	}
}

func TestPrintCallerWithInfoDepth(t *testing.T) {
	logger := NewLogger("print-caller-depth")
	logger.SetInfoDepth(1)
	cases := []struct {
		name string
		emit func()
	}{
		{"Print", func() { logger.Print("message") }},
		{"Printf", func() { logger.Printf("%s", "message") }},
		{"Println", func() { logger.Println("message") }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client := CreateClient(logger.Namespace)
			t.Cleanup(func() { _ = client.Destroy() })
			_, file, line, _ := runtime.Caller(0)
			test.emit()
			wantFile := fmt.Sprintf("%s:%d", filepath.Base(file), line+1)
			entry, ok := getEntry(client, time.Second)
			if !ok {
				t.Fatal("timed out waiting for print entry")
			}
			if entry.File != wantFile {
				t.Errorf("File = %q, want %q", entry.File, wantFile)
			}
		})
	}
	if logger.FileInfoDepth != 1 {
		t.Errorf("Print changed logger depth to %d", logger.FileInfoDepth)
	}
}
