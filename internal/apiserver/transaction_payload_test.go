package apiserver

import (
	"strings"
	"testing"
)

func TestTransactionStorageKey(t *testing.T) {
	got := transactionStorageKey("default", "txn-1")
	want := "/harikube/transaction/default/txn-1"
	if got != want {
		t.Errorf("transactionStorageKey() = %q, want %q", got, want)
	}
}

func TestBuildTransactionCommitPayload(t *testing.T) {
	payload, err := buildTransactionCommitPayload("default", "txn-1", map[string][]byte{
		"/registry/pods/default/pod-1": []byte(`{"kind":"Pod"}`),
	})
	if err != nil {
		t.Fatalf("buildTransactionCommitPayload() error = %v", err)
	}

	text := string(payload)
	for _, fragment := range []string{
		`"kind":"Transaction"`,
		`"apiVersion":"api-extension.harikube.info/v1"`,
		`"name":"txn-1"`,
		`"namespace":"default"`,
		`"/registry/pods/default/pod-1"`,
		`"spec"`,
		`"specs"`,
	} {
		if !strings.Contains(text, fragment) {
			t.Errorf("payload missing fragment %q: %s", fragment, text)
		}
	}
}
