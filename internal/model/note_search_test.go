package model

import "testing"

func TestNoteSearchExcerpt(t *testing.T) {
	for _, tc := range []struct{ body, query, match string }{
		{"会议记录：云笔记需要保护草稿", "云笔记", "云笔记"},
		{"Hello WORLD", "world", "WORLD"},
		{"<script>alert(1)</script>", "script", "script"},
		{"只有标题命中", "不存在", ""},
		{"", "测试", ""},
	} {
		n := &Note{ContentMD: tc.body}
		got := n.SearchExcerpt(tc.query)
		if got.Match != tc.match {
			t.Errorf("%q: got %+v", tc.query, got)
		}
	}
}
