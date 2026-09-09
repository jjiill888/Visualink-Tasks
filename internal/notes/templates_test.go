package notes

import (
	"bytes"
	"strings"
	"testing"
	"visualink/internal/model"
)

func TestSearchAndPermissionTemplates(t *testing.T) {
	t.Chdir("../..")
	InitTemplates()
	n := &model.Note{ID: 1, OwnerID: 1, Title: "标题", ContentMD: "<script>alert(1)</script> 云笔记", Visibility: "private"}
	var out bytes.Buffer
	err := partials.ExecuteTemplate(&out, "notes_list_partial.html", map[string]any{
		"CurrentUserID": int64(1), "Notes": []*model.Note{n}, "Query": "云笔记",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<mark>云笔记</mark>") || strings.Contains(out.String(), "<script>") {
		t.Fatalf("unsafe or missing excerpt: %s", &out)
	}
	for _, visibility := range []string{"private", "public", "restricted"} {
		n.Visibility = visibility
		out.Reset()
		if err := partials.ExecuteTemplate(&out, "note_perms_partial.html", map[string]any{"Note": n}); err != nil {
			t.Fatal(err)
		}
		if strings.Count(out.String(), `aria-pressed="true"`) != 1 {
			t.Fatalf("expected one selected permission: %s", &out)
		}
		if !strings.Contains(out.String(), "所有已登录用户均可查看和编辑") {
			t.Fatal("missing permission scope")
		}
	}
}
