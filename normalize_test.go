package didweb_test

import (
	"github.com/reiver/go-didweb"

	"testing"
)

func TestNormalize(t *testing.T) {

	tests := []struct{
		DID string
		Expected string
	}{
		{
			DID: "",
			Expected: "",
		},



		{
			DID: "apple",
			Expected: "",
		},
		{
			DID: "banana",
			Expected: "",
		},
		{
			DID: "cherry",
			Expected: "",
		},



		{
			DID: "did:once:one",
			Expected: "",
		},
		{
			DID: "did:twice:two",
			Expected: "",
		},
		{
			DID: "did:plc:ewvi7nxzyoun6zhxrhs64oiz",
			Expected: "",
		},



		// A DID-Web needs a domain-name.
		{
			DID: "did:web:",
			Expected: "",
		},



		// A DID method-name must be lower-case. Normalizing cannot fix that.
		{
			DID: "did:WEB:example.com",
			Expected: "",
		},
		{
			DID: "DID:WEB:example.com",
			Expected: "",
		},
		{
			DID: "did:Web:example.com",
			Expected: "",
		},



		// Already normalized.
		{
			DID: "did:web:example.com",
			Expected: "did:web:example.com",
		},
		{
			DID: "did:web:localhost",
			Expected: "did:web:localhost",
		},
		{
			DID: "did:web:xn--bcher-kva.example",
			Expected: "did:web:xn--bcher-kva.example",
		},



		// URI schemes are case-insensitive.
		{
			DID: "DID:web:example.com",
			Expected: "did:web:example.com",
		},
		{
			DID: "dId:web:example.com",
			Expected: "did:web:example.com",
		},
		{
			DID: "DiD:web:example.com",
			Expected: "did:web:example.com",
		},



		// Internet domain-names are case-insensitive.
		{
			DID: "did:web:Example.COM",
			Expected: "did:web:example.com",
		},
		{
			DID: "did:web:EXAMPLE.COM",
			Expected: "did:web:example.com",
		},
		{
			DID: "did:web:MiRrOr.ExAmPlE.cOm",
			Expected: "did:web:mirror.example.com",
		},
		{
			DID: "DID:WEb:example.com",
			Expected: "",
		},
		{
			DID: "DID:web:Example.COM",
			Expected: "did:web:example.com",
		},



		// The hexadecimal digits of a percent-encoding are made upper-case.
		{
			DID: "did:web:localhost%3A2583",
			Expected: "did:web:localhost%3A2583",
		},
		{
			DID: "did:web:localhost%3a2583",
			Expected: "did:web:localhost%3A2583",
		},
		{
			DID: "did:web:LocalHost%3a2583",
			Expected: "did:web:localhost%3A2583",
		},
		{
			DID: "did:web:example.com%3a8080",
			Expected: "did:web:example.com%3A8080",
		},
		// A DID-Web path is case-sensitive, and is left alone.
		{
			DID: "did:web:example.com:users:joeblow",
			Expected: "did:web:example.com:users:joeblow",
		},
		{
			DID: "did:web:example.com:Users:JoeBlow",
			Expected: "did:web:example.com:Users:JoeBlow",
		},
		{
			DID: "did:web:Example.COM:Users:JoeBlow",
			Expected: "did:web:example.com:Users:JoeBlow",
		},
		{
			DID: "DID:web:Example.COM%3a8080:Users:JoeBlow",
			Expected: "did:web:example.com%3A8080:Users:JoeBlow",
		},



		// Percent-encoding in the path is made upper-case too, but its letter-case is not changed.
		{
			DID: "did:web:example.com:a%2fB",
			Expected: "did:web:example.com:a%2FB",
		},



		// An internationalized domain-name is turned into punycode.
		{
			DID: "did:web:xn--bcher-kva.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:XN--BCHER-KVA.EXAMPLE",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:bücher.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:BÜCHER.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "DID:web:BÜCHER.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:例え.テスト",
			Expected: "did:web:xn--r8jz45g.xn--zckzah",
		},



		// A percent-encoded domain-name is percent-decoded first, and then turned into punycode.
		{
			DID: "did:web:b%c3%bccher.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:b%C3%BCcher.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:B%C3%9CCHER.example",
			Expected: "did:web:xn--bcher-kva.example",
		},
		{
			DID: "did:web:B%C3%9CCHER.example%3a8080",
			Expected: "did:web:xn--bcher-kva.example%3A8080",
		},



		// Punycode is non-transitional: "straße" does NOT become "strasse".
		{
			DID: "did:web:straße.example",
			Expected: "did:web:xn--strae-oqa.example",
		},



		// A domain-name that cannot be turned into punycode.
		{
			DID: "did:web:-bad.ünicode",
			Expected: "",
		},



		// A DID-Web path is left alone, so a non-ASCII one cannot be made canonical.
		{
			DID: "did:web:example.com:ünicode",
			Expected: "",
		},



		// A percent-encoding that was cut short is left alone.
		{
			DID: "did:web:example.com%",
			Expected: "did:web:example.com%",
		},
		{
			DID: "did:web:example.com%A",
			Expected: "did:web:example.com%A",
		},
		{
			DID: "did:web:EXAMPLE.com%A",
			Expected: "did:web:example.com%A",
		},
	}

	for testNumber, test := range tests {

		actual := didweb.Normalize(test.DID)
		expected := test.Expected

		if expected != actual {
			t.Errorf("For test #%d, the actual normalized DID-Web was not what was expected.", testNumber)
			t.Logf("DID:      %q", test.DID)
			t.Logf("EXPECTED: %q", expected)
			t.Logf("ACTUAL:   %q", actual)
			continue
		}
	}
}

// TestNormalize_idempotent makes sure that normalizing an already normalized DID-Web changes nothing.
func TestNormalize_idempotent(t *testing.T) {

	tests := []struct{
		DID string
	}{
		{
			DID: "did:web:example.com",
		},
		{
			DID: "DID:web:Example.COM",
		},
		{
			DID: "did:web:localhost%3a2583",
		},
		{
			DID: "did:web:Example.COM%3a8080:Users:JoeBlow",
		},
		{
			DID: "did:web:b%c3%bccher.example",
		},
		{
			DID: "did:web:BÜCHER.example",
		},
		{
			DID: "did:web:straße.example",
		},
	}

	for testNumber, test := range tests {

		once := didweb.Normalize(test.DID)
		twice := didweb.Normalize(once)

		if once != twice {
			t.Errorf("For test #%d, normalizing an already normalized DID-Web changed it.", testNumber)
			t.Logf("DID:   %q", test.DID)
			t.Logf("ONCE:  %q", once)
			t.Logf("TWICE: %q", twice)
			continue
		}
	}
}

// TestNormalize_isDIDWeb makes sure that whatever Normalize returns is still a DID-Web.
func TestNormalize_isDIDWeb(t *testing.T) {

	tests := []struct{
		DID string
	}{
		{
			DID: "did:web:example.com",
		},
		{
			DID: "DID:web:Example.COM",
		},
		{
			DID: "did:web:localhost%3a2583",
		},
		{
			DID: "did:web:Example.COM:Users:JoeBlow",
		},
	}

	for testNumber, test := range tests {

		normalized := didweb.Normalize(test.DID)

		if "" == normalized {
			t.Errorf("For test #%d, expected a DID-Web to be normalized, but it was not.", testNumber)
			t.Logf("DID: %q", test.DID)
			continue
		}

		if !didweb.IsDIDWeb(normalized) {
			t.Errorf("For test #%d, the normalized DID-Web is not a DID-Web.", testNumber)
			t.Logf("DID:        %q", test.DID)
			t.Logf("NORMALIZED: %q", normalized)
			continue
		}
	}
}
