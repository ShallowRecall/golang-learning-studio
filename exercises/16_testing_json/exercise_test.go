package stdlibx

import (
	"strings"
	"testing"
)

func TestEncodeProfileAndFormatDate(t *testing.T) {
	out, err := EncodeProfile(UserProfile{Name: "Recall", Bio: "", Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"name":"Recall"`) || strings.Contains(out, "bio") || strings.Contains(out, "secret") {
		t.Errorf("JSON Tag 序列化不符合预期: %s", out)
	}

	d, err := FormatDateOnly("2026-11-26 21:30:00")
	if err != nil || d != "2026-11-26" {
		t.Errorf("FormatDateOnly = (%q, %v); 期望 (%q, nil)", d, err, "2026-11-26")
	}
}
