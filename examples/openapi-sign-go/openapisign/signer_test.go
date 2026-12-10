package openapisign

import (
	"strings"
	"testing"
)

func TestCanonicalBodyNestedObject(t *testing.T) {
	body := []byte(`{
  "shipping": {
    "name": "Zhang San",
    "address": {
      "line1": "No.123 Street",
      "city": "Guangzhou",
      "state": "Guangdong",
      "country": "CN",
      "postal_code": "510000",
      "line2": "Room 401"
    }
  }
}`)

	got, err := CanonicalBody(body)
	if err != nil {
		t.Fatal(err)
	}
	want := "city=Guangzhou&country=CN&line1=No.123 Street&line2=Room 401&postal_code=510000&state=Guangdong&name=Zhang San"
	if got != want {
		t.Fatalf("canonical body mismatch\nwant: %s\n got: %s", want, got)
	}
}

func TestObjectArrayKeepsOrder(t *testing.T) {
	body := []byte(`{"products":[{"name":"B","quantity":2},{"name":"A","quantity":1}]}`)
	got, err := CanonicalBody(body)
	if err != nil {
		t.Fatal(err)
	}
	want := "name=B&quantity=2&name=A&quantity=1"
	if got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
}

func TestScalarArrayIsIgnored(t *testing.T) {
	got, err := CanonicalBody([]byte(`{"name":"demo","tags":["A","B"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got != "name=demo" {
		t.Fatalf("want %q, got %q", "name=demo", got)
	}
}

func TestBuildCanonicalKeepsQueryAndBodyLines(t *testing.T) {
	got, err := BuildCanonical(
		"post",
		"/api/merchant/payment/create",
		map[string]string{"version": "2", "channel": "card"},
		[]byte(`{"currency_code":"USD","amount":100}`),
		1724461200000,
		"nonce-1",
	)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 lines, got %d: %q", len(lines), got)
	}
	if lines[2] != "channel=card&version=2" {
		t.Fatalf("unexpected query line: %q", lines[2])
	}
	if len(lines[3]) != 64 {
		t.Fatalf("expected SHA-256 hex body line, got %q", lines[3])
	}
}
