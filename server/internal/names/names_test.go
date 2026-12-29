package names

import "testing"

func TestBot(t *testing.T) {
	for _, good := range []string{"Topaz 2P", "abc", "深層宝石", "rook-to.e4_v2", "Ngọc Lục Bảo", "ａｂｃ"} {
		if _, _, err := Bot(good); err != nil {
			t.Errorf("%q: %v", good, err)
		}
	}
	for _, bad := range []string{
		"", "ab", " abc", "abc ", "a  b c", "-abc", "abc.", "a\nbc", "a\u200bbc", "a\u202ebc", "<b>x</b>", "z\u0301\u0301\u0301\u0301algo",
		"abcdefghijklmnopqrstuvwxy", "\u0301abc", "a/b/c", "gem😀gate",
	} {
		if name, _, err := Bot(bad); err == nil {
			t.Errorf("%q: accepted as %q", bad, name)
		}
	}
	_, a, _ := Bot("Straße ＡＢＣ")
	_, b, _ := Bot("strasse abc")
	if a != b {
		t.Errorf("keys differ: %q and %q", a, b)
	}
}
