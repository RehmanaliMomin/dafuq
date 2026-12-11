package rules

import (
	"strings"
)

// switch_lang: the command was typed with a non-English keyboard layout.
// Every table below is copied verbatim from thefuck's rule; all string
// handling is done on runes (Python indexes code points).

var switchLangTarget = []rune(`qwertyuiop[]asdfghjkl;'zxcvbnm,./QWERTYUIOP{}ASDFGHJKL:"ZXCVBNM<>?`)

var switchLangGreek = `;ςερτυθιοπ[]ασδφγηξκλ΄ζχψωβνμ,./:΅ΕΡΤΥΘΙΟΠ{}ΑΣΔΦΓΗΞΚΛ¨"ΖΧΨΩΒΝΜ<>?`

var switchLangKorean = `ㅂㅈㄷㄱㅅㅛㅕㅑㅐㅔ[]ㅁㄴㅇㄹㅎㅗㅓㅏㅣ;'ㅋㅌㅊㅍㅠㅜㅡ,./ㅃㅉㄸㄲㅆㅛㅕㅑㅒㅖ{}ㅁㄴㅇㄹㅎㅗㅓㅏㅣ:"ㅋㅌㅊㅍㅠㅜㅡ<>?`

var switchLangSourceLayouts = []string{
	`йцукенгшщзхъфывапролджэячсмитьбю.ЙЦУКЕНГШЩЗХЪФЫВАПРОЛДЖЭЯЧСМИТЬБЮ,`,
	`йцукенгшщзхїфівапролджєячсмитьбю.ЙЦУКЕНГШЩЗХЇФІВАПРОЛДЖЄЯЧСМИТЬБЮ,`,
	`ضصثقفغعهخحجچشسیبلاتنمکگظطزرذدپو./ًٌٍَُِّْ][}{ؤئيإأآة»«:؛كٓژٰ‌ٔء><؟`,
	`/'קראטוןםפ][שדגכעיחלךף,זסבהנמצתץ.QWERTYUIOP{}ASDFGHJKL:"ZXCVBNM<>?`,
	switchLangGreek,
	switchLangKorean,
}

var switchLangGreekMap = map[rune]rune{
	';': 'q',
	'ς': 'w',
	'ε': 'e',
	'ρ': 'r',
	'τ': 't',
	'υ': 'y',
	'θ': 'u',
	'ι': 'i',
	'ο': 'o',
	'π': 'p',
	'[': '[',
	']': ']',
	'α': 'a',
	'σ': 's',
	'δ': 'd',
	'φ': 'f',
	'γ': 'g',
	'η': 'h',
	'ξ': 'j',
	'κ': 'k',
	'λ': 'l',
	'΄': '\'',
	'ζ': 'z',
	'χ': 'x',
	'ψ': 'c',
	'ω': 'v',
	'β': 'b',
	'ν': 'n',
	'μ': 'm',
	',': ',',
	'.': '.',
	'/': '/',
	':': 'Q',
	'΅': 'W',
	'Ε': 'E',
	'Ρ': 'R',
	'Τ': 'T',
	'Υ': 'Y',
	'Θ': 'U',
	'Ι': 'I',
	'Ο': 'O',
	'Π': 'P',
	'{': '{',
	'}': '}',
	'Α': 'A',
	'Σ': 'S',
	'Δ': 'D',
	'Φ': 'F',
	'Γ': 'G',
	'Η': 'H',
	'Ξ': 'J',
	'Κ': 'K',
	'Λ': 'L',
	'¨': ':',
	'"': '"',
	'Ζ': 'Z',
	'Χ': 'X',
	'Ψ': 'C',
	'Ω': 'V',
	'Β': 'B',
	'Ν': 'N',
	'Μ': 'M',
	'<': '<',
	'>': '>',
	'?': '?',
	'ά': 'a',
	'έ': 'e',
	'ύ': 'y',
	'ί': 'i',
	'ό': 'o',
	'ή': 'h',
	'ώ': 'v',
	'Ά': 'A',
	'Έ': 'E',
	'Ύ': 'Y',
	'Ί': 'I',
	'Ό': 'O',
	'Ή': 'H',
	'Ώ': 'V',
}

var switchLangHeadList = []string{"ㄱ", "ㄲ", "ㄴ", "ㄷ", "ㄸ", "ㄹ", "ㅁ", "ㅂ", "ㅃ", "ㅅ", "ㅆ", "ㅇ", "ㅈ", "ㅉ", "ㅊ", "ㅋ", "ㅌ", "ㅍ", "ㅎ"}
var switchLangBodyList = []string{"ㅏ", "ㅐ", "ㅑ", "ㅒ", "ㅓ", "ㅔ", "ㅕ", "ㅖ", "ㅗ", "ㅘ", "ㅙ", "ㅚ", "ㅛ", "ㅜ", "ㅝ", "ㅞ", "ㅟ", "ㅠ", "ㅡ", "ㅢ", "ㅣ"}
var switchLangTailList = []string{" ", "ㄱ", "ㄲ", "ㄳ", "ㄴ", "ㄵ", "ㄶ", "ㄷ", "ㄹ", "ㄺ", "ㄻ", "ㄼ", "ㄽ", "ㄾ", "ㄿ", "ㅀ", "ㅁ", "ㅂ", "ㅄ", "ㅅ", "ㅆ", "ㅇ", "ㅈ", "ㅊ", "ㅋ", "ㅌ", "ㅍ", "ㅎ"}
var switchLangDoubleList = []string{"ㅘ", "ㅙ", "ㅚ", "ㅝ", "ㅞ", "ㅟ", "ㅢ", "ㄳ", "ㄵ", "ㄶ", "ㄺ", "ㄻ", "ㄼ", "ㄽ", "ㄾ", "ㅀ", "ㅄ"}
var switchLangDoubleModList = []string{"ㅗㅏ", "ㅗㅐ", "ㅗㅣ", "ㅜㅓ", "ㅜㅔ", "ㅜㅣ", "ㅡㅣ", "ㄱㅅ", "ㄴㅈ", "ㄴㅎ", "ㄹㄱ", "ㄹㅁ", "ㄹㅂ", "ㄹㅅ", "ㄹㅌ", "ㄹㅎ", "ㅂㅅ"}

func switchLangIsKorean(r rune) bool {
	return ('ㄱ' <= r && r <= 'ㅎ') || ('ㅏ' <= r && r <= 'ㅣ') || ('가' <= r && r <= '힣')
}

func switchLangHasKorean(s string) bool {
	for _, r := range s {
		if switchLangIsKorean(r) {
			return true
		}
	}
	return false
}

// switchLangMatchedLayout is _get_matched_layout: the first source layout
// containing every character of every space-separated part ("-" and "_"
// are always allowed). Returns "" when none matches.
func switchLangMatchedLayout(script string) string {
	cmd := strings.Split(script, " ")
	for _, layout := range switchLangSourceLayouts {
		allMatch := true
		for _, part := range cmd {
			for _, ch := range part {
				if !strings.ContainsRune(layout, ch) && ch != '-' && ch != '_' {
					allMatch = false
					break
				}
			}
			if !allMatch {
				break
			}
		}
		if allMatch {
			return layout
		}
	}
	return ""
}

func switchLangSwitch(ch rune, layout []rune) rune {
	for i, r := range layout {
		if r == ch {
			if i < len(switchLangTarget) {
				return switchLangTarget[i]
			}
			// Python would raise IndexError here; keep the character.
			return ch
		}
	}
	return ch
}

func switchLangSwitchCommand(script, layout string) string {
	var b strings.Builder
	if layout == switchLangGreek {
		for _, ch := range script {
			if t, ok := switchLangGreekMap[ch]; ok {
				b.WriteRune(t)
			} else {
				b.WriteRune(ch)
			}
		}
		return b.String()
	}
	lr := []rune(layout)
	for _, ch := range script {
		b.WriteRune(switchLangSwitch(ch, lr))
	}
	return b.String()
}

func switchLangChangeDouble(ch string) string {
	for i, d := range switchLangDoubleList {
		if d == ch {
			return switchLangDoubleModList[i]
		}
	}
	return ch
}

// switchLangDecomposeKorean splits Hangul syllables into their jamo and
// double jamo into their two keystrokes.
func switchLangDecomposeKorean(script string) string {
	var b strings.Builder
	for _, ch := range script {
		if '가' <= ch && ch <= '힣' {
			ord := int(ch - '가')
			hd := ord / 588
			bd := (ord - 588*hd) / 28
			tl := ord - 588*hd - 28*bd
			for _, j := range []string{switchLangHeadList[hd], switchLangBodyList[bd], switchLangTailList[tl]} {
				if j != " " {
					b.WriteString(switchLangChangeDouble(j))
				}
			}
		} else {
			b.WriteString(switchLangChangeDouble(string(ch)))
		}
	}
	return b.String()
}

func init() {
	Register(Rule{
		Name: "switch_lang",
		Match: func(c *Command) bool {
			if !strings.Contains(c.Output, "not found") {
				return false
			}
			if switchLangHasKorean(c.Script) {
				return true
			}
			layout := switchLangMatchedLayout(c.Script)
			return layout != "" && switchLangSwitchCommand(c.Script, layout) != Sys.Alias
		},
		GetNewCommand: func(c *Command) []string {
			script := c.Script
			if switchLangHasKorean(script) {
				script = switchLangDecomposeKorean(script)
			}
			layout := switchLangMatchedLayout(script)
			if layout == "" {
				return nil
			}
			return one(switchLangSwitchCommand(script, layout))
		},
	})
}
