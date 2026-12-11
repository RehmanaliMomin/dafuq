package rules

import "strings"

// whois: match any `whois <arg>` and then
//   - with a slash, keep only the FQDN (whois https://en.wikipedia.org/ -> whois en.wikipedia.org);
//   - otherwise drop left-most subdomains one by one.

// whoisURLParts is the netloc/path subset of Python's urllib.parse.urlparse.
func whoisURLParts(url string) (netloc, path string) {
	scheme := ""
	if i := strings.IndexByte(url, ':'); i > 0 && whoisIsAlpha(url[0]) {
		valid := true
		for j := 0; j < i; j++ {
			ch := url[j]
			if !(whoisIsAlpha(ch) || (ch >= '0' && ch <= '9') || ch == '+' || ch == '-' || ch == '.') {
				valid = false
				break
			}
		}
		if valid {
			scheme, url = strings.ToLower(url[:i]), url[i+1:]
		}
	}
	if strings.HasPrefix(url, "//") {
		rest := url[2:]
		end := strings.IndexAny(rest, "/?#")
		if end < 0 {
			end = len(rest)
		}
		netloc, url = rest[:end], rest[end:]
	}
	if i := strings.IndexByte(url, '#'); i >= 0 {
		url = url[:i]
	}
	if i := strings.IndexByte(url, '?'); i >= 0 {
		url = url[:i]
	}
	// urlparse splits ";params" off the last path segment for these schemes.
	switch scheme {
	case "", "ftp", "hdl", "prospero", "http", "imap", "https", "shttp", "rtsp",
		"rtspu", "sip", "sips", "mms", "sftp", "tel":
		if strings.Contains(url, ";") {
			var i int
			if strings.Contains(url, "/") {
				i = strings.IndexByte(url[strings.LastIndexByte(url, '/'):], ';')
				if i >= 0 {
					i += strings.LastIndexByte(url, '/')
				}
			} else {
				i = strings.IndexByte(url, ';')
			}
			if i >= 0 {
				url = url[:i]
			}
		}
	}
	return netloc, url
}

func whoisIsAlpha(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func init() {
	Register(Rule{
		Name: "whois",
		Match: forAppAtLeast(func(c *Command) bool {
			return true
		}, 1, "whois"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil
			}
			url := parts[1]
			if strings.Contains(c.Script, "/") {
				netloc, _ := whoisURLParts(url)
				return one("whois " + netloc)
			}
			if strings.Contains(c.Script, ".") {
				_, p := whoisURLParts(url)
				path := strings.Split(p, ".")
				out := []string{}
				for n := 1; n < len(path); n++ {
					out = append(out, "whois "+strings.Join(path[n:], "."))
				}
				return out
			}
			return nil
		},
	})
}
