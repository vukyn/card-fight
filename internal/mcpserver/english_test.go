package mcpserver

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// isVietnameseLetter reports a letter English text never uses: ă â đ ê ô ơ ư (either case) and
// every vowel carrying a Vietnamese tone mark (grave, acute, hook above, tilde, dot below).
func isVietnameseLetter(r rune) bool {
	if strings.ContainsRune("ăâđêôơưĂÂĐÊÔƠƯàáãèéìíòóõùúýÀÁÃÈÉÌÍÒÓÕÙÚÝĩũĨŨ", r) {
		return true
	}
	// Latin Extended Additional: the precomposed Vietnamese vowels (ạ ả ấ ... ỹ).
	return r >= 0x1EA0 && r <= 0x1EF9
}

// TestToolDescriptionsEnglish (AGT-016): every tool description and input schema the agent
// reads is English, with no Vietnamese letter.
func TestToolDescriptionsEnglish(t *testing.T) {
	_, cs, _ := setup(t, true)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("no tools listed")
	}
	for _, tool := range res.Tools {
		schema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		for part, text := range map[string]string{"description": tool.Description, "input schema": string(schema)} {
			if at := strings.IndexFunc(text, isVietnameseLetter); at >= 0 {
				t.Errorf("tool %s %s holds Vietnamese near %q", tool.Name, part, text[max(0, at-40):min(len(text), at+40)])
			}
		}
	}
}
