package didweb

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
// Note that Normalize does NOT validate the domain-name or the path. It only makes a DID-Web canonical.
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

	var buffer [256]byte
	var p []byte = buffer[0:0]

	p = append(p, prefix...)
	p = appendLowerCased(p, host)
	p = appendAsIs(p, path)

	return string(p)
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
