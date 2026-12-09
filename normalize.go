package didweb

import (
	"net/url"

	"golang.org/x/net/idna"
)

// Normalize returns the normalized (canonical) form of a DID-Web.
//
// Normalize returns an empty string if what it is given is not a DID-Web.
//
// For example:
//
//	var did string = "DID:web:Example.COM"
//
//	normalized := didweb.Normalize(did)
//
//	// normalized == "did:web:example.com"
//
// Also, for example:
//
//	var did string = "did:web:Example.COM%3a8080:Users:JoeBlow"
//
//	normalized := didweb.Normalize(did)
//
//	// normalized == "did:web:example.com%3A8080:Users:JoeBlow"
//
// Normalizing a DID-Web means:
//
//	• the "did:" scheme is made lower-case — URI / URL / IRI schemes are case-insensitive,
//	• the domain-name is made lower-case — Internet domain-names are case-insensitive,
//	• and the hexadecimal digits of any percent-encoding are made upper-case (ex: "%3a" becomes "%3A").
//
// The path of a DID-Web (ex: the "users:joeblow" of "did:web:example.com:users:joeblow") is left alone,
// except for its percent-encoding.
// A DID-Web path becomes the path of an HTTP URL (see [DocURI]), and HTTP URL paths are case-sensitive.
//
// A percent-encoding that was cut short (ex: the "%a" of "did:web:example.com%a") is left alone, along with everything after it.
//
// An internationalized domain-name is turned into punycode:
//
//	var did string = "did:web:BÜCHER.example"
//
//	normalized := didweb.Normalize(did)
//
//	// normalized == "did:web:xn--bcher-kva.example"
//
// Strictly, a DID cannot contain a non-ASCII byte at all — the DID syntax allows only ASCII letters, digits, ".", "-", "_", ":",
// and percent-encoding (see https://www.w3.org/TR/did-core/#did-syntax ) — so an internationalized domain-name is supposed to
// already be in punycode. Normalize is generous about that, and converts it, rather than refusing.
// A percent-encoded domain-name is percent-decoded first, so "did:web:b%C3%BCcher.example" also becomes
// "did:web:xn--bcher-kva.example".
//
// Normalize returns an empty string if the domain-name cannot be turned into punycode, or if the path is not all ASCII.
// (A DID-Web path is left alone, so there is nothing Normalize could do to make a non-ASCII one canonical.)
//
// Note that Normalize does NOT otherwise validate the domain-name or the path. It only makes a DID-Web canonical.
func Normalize(did string) string {
	if !IsDIDWeb(did) {
		return ""
	}

	const prefix string = "did:web:"

	// IsDIDWeb has already made sure that the first len(prefix) bytes are "did:web:" —
	// with the "did:" possibly in a different letter-case, but the same length.
	var str string = did[len(prefix):]

	var host string = str
	var path string

	{
		var index int = indexByte(str, ':')
		if 0 <= index {
			host = str[:index]
			path = str[index:]
		}
	}

	normalizedHost, ok := normalizeHost(host)
	if !ok {
		return ""
	}

	// A DID-Web path becomes the path of an HTTP URL, and an HTTP URL path is case-sensitive,
	// so there is nothing to make canonical about a non-ASCII one.
	if !isASCII(path) {
		return ""
	}

	var buffer [256]byte
	var p []byte = buffer[0:0]

	p = append(p, prefix...)
	p = append(p, normalizedHost...)
	p = appendAsIs(p, path)

	return string(p)
}

// normalizeHost returns the canonical form of the host of a DID-Web, and whether it could be made canonical.
//
// The host of a DID-Web is a domain-name, and — maybe — a port. A DID-Web gives a port by percent-encoding
// the colon that separates it from the domain-name (ex: the "localhost%3A2583" of "did:web:localhost%3A2583").
func normalizeHost(host string) (string, bool) {
	var domainName string = host
	var port string
	var hasPort bool

	{
		var index int = indexPercentEncodedColon(host)
		if 0 <= index {
			domainName = host[:index]
			port = host[index+len("%3A"):]
			hasPort = true
		}
	}

	normalizedDomainName, ok := normalizeDomainName(domainName)
	if !ok {
		return "", false
	}

	if !hasPort {
		return normalizedDomainName, true
	}

	if !isASCII(port) {
		return "", false
	}

	var buffer [256]byte
	var p []byte = buffer[0:0]

	p = append(p, normalizedDomainName...)
	p = append(p, "%3A"...)
	p = appendLowerCased(p, port)

	return string(p), true
}

// normalizeDomainName returns the canonical form of the domain-name of a DID-Web, and whether it could be made canonical.
//
// A domain-name that is already plain ASCII, with no percent-encoding, is just made lower-case.
// Anything else is percent-decoded and then turned into punycode — which also makes it lower-case.
func normalizeDomainName(domainName string) (string, bool) {
	var buffer [256]byte

	if isASCII(domainName) && indexByte(domainName, '%') < 0 {
		return string(appendLowerCased(buffer[0:0], domainName)), true
	}

	decoded, err := url.PathUnescape(domainName)
	if nil != err {
		// The percent-encoding is broken. There is nothing to decode, so leave it be — except for its letter-case.
		if !isASCII(domainName) {
			return "", false
		}

		return string(appendLowerCased(buffer[0:0], domainName)), true
	}

	// idna.Lookup is non-transitional, so (for example) "straße.example" becomes "xn--strae-oqa.example"
	// rather than "strasse.example". It also lower-cases.
	punycoded, err := idna.Lookup.ToASCII(decoded)
	if nil != err {
		return "", false
	}

	return punycoded, true
}

// indexPercentEncodedColon returns the index of the first percent-encoded colon ("%3A", in either letter-case) in 'str', or -1 if there is none.
func indexPercentEncodedColon(str string) int {
	var length int = len(str)

	for i:=0; i+2 < length; i++ {
		if '%' != str[i] {
			continue
		}
		if '3' != str[i+1] {
			continue
		}
		if 'A' != str[i+2] && 'a' != str[i+2] {
			continue
		}

		return i
	}

	return -1
}

// appendLowerCased appends 'str' to 'p' — with its letters made lower-case, and the hexadecimal digits of any percent-encoding made upper-case.
func appendLowerCased(p []byte, str string) []byte {
	var length int = len(str)

	for i:=0; i<length; i++ {
		var b byte = str[i]

		if '%' == b {
			if length <= i+2 {
				// A percent-encoding that was cut short. Copy what is left of it, unchanged.
				return append(p, str[i:]...)
			}

			p = append(p, '%', upperCasedHexDigit(str[i+1]), upperCasedHexDigit(str[i+2]))
			i += 2
			continue
		}

		switch {
		case 'A' <= b && b <= 'Z':
			p = append(p, b-'A'+'a')
		default:
			p = append(p, b)
		}
	}

	return p
}

// appendAsIs appends 'str' to 'p' — with its letter-case left alone, but the hexadecimal digits of any percent-encoding made upper-case.
func appendAsIs(p []byte, str string) []byte {
	var length int = len(str)

	for i:=0; i<length; i++ {
		var b byte = str[i]

		if '%' == b {
			if length <= i+2 {
				// A percent-encoding that was cut short. Copy what is left of it, unchanged.
				return append(p, str[i:]...)
			}

			p = append(p, '%', upperCasedHexDigit(str[i+1]), upperCasedHexDigit(str[i+2]))
			i += 2
			continue
		}

		p = append(p, b)
	}

	return p
}

// upperCasedHexDigit returns 'b' made upper-case, if 'b' is one of the letters a hexadecimal digit can be.
func upperCasedHexDigit(b byte) byte {
	if 'a' <= b && b <= 'f' {
		return b - 'a' + 'A'
	}

	return b
}

// isASCII returns whether every byte of 'str' is ASCII.
func isASCII(str string) bool {
	var length int = len(str)

	for i:=0; i<length; i++ {
		if 0x80 <= str[i] {
			return false
		}
	}

	return true
}

// indexByte returns the index of the first 'b' in 'str', or -1 if there is none.
func indexByte(str string, b byte) int {
	var length int = len(str)

	for i:=0; i<length; i++ {
		if b == str[i] {
			return i
		}
	}

	return -1
}
