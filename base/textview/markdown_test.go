package textview

import (
	"reflect"
	"regexp"
	"testing"
)

func TestParseBlocks(t *testing.T) {
	doc := Parse("# Getting started!\n\nSome **bold** and *soft*\ntext with `code`, ~~gone~~ and [a link](https://x.y \"T\").\n\n" +
		"- [x] done\n- [ ] open\n\n3. three\n4. four\n\n```go title=x\nfunc main() {}\n```\n\n---\n\n" +
		"| A | B |\n|:--|--:|\n| 1 | 2 |\n\n> quoted\n\nSee https://nsgo.dev and line<br>break.")
	want := []Block{
		Heading{Level: 1, Content: []Inline{Text{"Getting started!"}}, Anchor: "getting-started"},
		Paragraph{Content: []Inline{
			Text{"Some "}, Strong{[]Inline{Text{"bold"}}}, Text{" and "}, Emphasis{[]Inline{Text{"soft"}}},
			Text{" text with "}, Code{"code"}, Text{", "}, Strikethrough{[]Inline{Text{"gone"}}}, Text{" and "},
			Link{URL: "https://x.y", Title: "T", Content: []Inline{Text{"a link"}}}, Text{"."},
		}},
		List{Items: []ListItem{
			{Task: true, Done: true, Children: []Block{Paragraph{[]Inline{Text{"done"}}}}},
			{Task: true, Children: []Block{Paragraph{[]Inline{Text{"open"}}}}},
		}},
		List{Ordered: true, Start: 3, Items: []ListItem{
			{Children: []Block{Paragraph{[]Inline{Text{"three"}}}}},
			{Children: []Block{Paragraph{[]Inline{Text{"four"}}}}},
		}},
		CodeBlock{Language: "go", Meta: "title=x", Code: "func main() {}"},
		Rule{},
		Table{Align: []ColumnAlign{AlignLeft, AlignRight},
			Head: []TableCell{{Content: []Inline{Text{"A"}}}, {Content: []Inline{Text{"B"}}}},
			Rows: [][]TableCell{{{Content: []Inline{Text{"1"}}}, {Content: []Inline{Text{"2"}}}}}},
		Blockquote{Children: []Block{Paragraph{[]Inline{Text{"quoted"}}}}},
		Paragraph{Content: []Inline{Text{"See "}, Link{URL: "https://nsgo.dev", Content: []Inline{Text{"https://nsgo.dev"}}},
			Text{" and line"}, Break{}, Text{"break."}}},
	}
	for i := range max(len(want), len(doc.Blocks)) {
		if i >= len(want) || i >= len(doc.Blocks) || !reflect.DeepEqual(doc.Blocks[i], want[i]) {
			var got, w any
			if i < len(doc.Blocks) {
				got = doc.Blocks[i]
			}
			if i < len(want) {
				w = want[i]
			}
			t.Errorf("block %d:\n got %#v\nwant %#v", i, got, w)
		}
	}
}

func TestParseAlertsAndFootnotes(t *testing.T) {
	doc := Parse("> [!WARNING]\n> Mind the *gap*.\n\nA claim[^src] and another[^2].\n\n[^src]: The source.\n[^2]: Second.")
	alert := Blockquote{Alert: AlertWarning, Children: []Block{
		Paragraph{[]Inline{Text{"Mind the "}, Emphasis{[]Inline{Text{"gap"}}}, Text{"."}}}}}
	if !reflect.DeepEqual(doc.Blocks[0], alert) {
		t.Errorf("alert = %#v", doc.Blocks[0])
	}
	para := Paragraph{[]Inline{Text{"A claim"}, FootnoteReference{"src", 1}, Text{" and another"}, FootnoteReference{"2", 2}, Text{"."}}}
	if !reflect.DeepEqual(doc.Blocks[1], para) {
		t.Errorf("references = %#v", doc.Blocks[1])
	}
	notes := []Footnote{
		{Label: "src", Index: 1, Children: []Block{Paragraph{[]Inline{Text{"The source."}}}}},
		{Label: "2", Index: 2, Children: []Block{Paragraph{[]Inline{Text{"Second."}}}}},
	}
	if !reflect.DeepEqual(doc.Footnotes, notes) {
		t.Errorf("footnotes = %#v", doc.Footnotes)
	}
}

func TestParseExtensions(t *testing.T) {
	ext := []Extension{
		{Name: "mention", Pattern: regexp.MustCompile(`@(?P<user>\w+)`)},
		{Name: "chart", Language: "chart"},
		{Name: "callout", Container: "note"},
	}
	doc := Parse("Hi @ann, see `@not` and **@bob**.\n\n```chart bar\n1,2\n```\n\n"+
		"::::note[Heads up]{kind=tip .wide #n1}\nInside *note*.\n\n:::note\nNested\n:::\n::::\n\n:::other\ntext", ext...)
	mention := func(u string) Custom {
		return Custom{Name: "mention", Text: "@" + u, Attributes: map[string]string{"1": u, "user": u}}
	}
	want := []Block{
		Paragraph{[]Inline{Text{"Hi "}, mention("ann"), Text{", see "}, Code{"@not"}, Text{" and "},
			Strong{[]Inline{mention("bob")}}, Text{"."}}},
		Custom{Name: "chart", Text: "1,2", Attributes: map[string]string{"meta": "bar"}},
		Custom{Name: "callout", Attributes: map[string]string{"label": "Heads up", "kind": "tip", "class": "wide", "id": "n1"},
			Children: []Block{
				Paragraph{[]Inline{Text{"Inside "}, Emphasis{[]Inline{Text{"note"}}}, Text{"."}}},
				Custom{Name: "callout", Children: []Block{Paragraph{[]Inline{Text{"Nested"}}}}},
			}},
		Paragraph{[]Inline{Text{":::other text"}}},
	}
	if !reflect.DeepEqual(doc.Blocks, want) {
		for i, b := range doc.Blocks {
			t.Logf("block %d: %#v", i, b)
		}
		t.Error("extensions were not read as custom nodes")
	}
}

func TestAnchorsAreUnique(t *testing.T) {
	doc := Parse("# Intro\n## Intro\n## API: `fetch()` & more\n# Intro")
	var got []string
	for _, b := range doc.Blocks {
		got = append(got, b.(Heading).Anchor)
	}
	if want := []string{"intro", "intro-1", "api-fetch--more", "intro-2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("anchors = %q, want %q", got, want)
	}
}

func TestPlainText(t *testing.T) {
	doc := Parse("a **b**\n\n- x\n- y\n\n| h | i |\n|---|---|\n| 1 | 2 |\n\nnote[^1]\n\n[^1]: n")
	if got, want := doc.PlainText(), "a b\n\nx\ny\n\nh\ti\n1\t2\n\nnote[1]\n\nn"; got != want {
		t.Errorf("PlainText = %q, want %q", got, want)
	}
}

func TestStandaloneAutolinksAndType7HTMLBlocks(t *testing.T) {
	autolinkCases := []struct {
		name  string
		src   string
		url   string
		label string
	}{
		{"https", "<https://example.com/issues/582#issuecomment-8461>", "https://example.com/issues/582#issuecomment-8461", "https://example.com/issues/582#issuecomment-8461"},
		{"http", "<http://example.com/path?a=1&b=2>", "http://example.com/path?a=1&b=2", "http://example.com/path?a=1&b=2"},
		{"mailto", "<mailto:user@example.com>", "mailto:user@example.com", "mailto:user@example.com"},
		{"email", "<user@example.com>", "mailto:user@example.com", "user@example.com"},
		{"custom-scheme", "<foo-bar+1.2://host/path>", "foo-bar+1.2://host/path", "foo-bar+1.2://host/path"},
	}
	for _, tc := range autolinkCases {
		for _, noHTML := range []bool{false, true} {
			name := tc.name
			if noHTML {
				name += "/NoHTML"
			}
			t.Run(name, func(t *testing.T) {
				doc := ParseWith("Intro:\n\n"+tc.src, Options{NoHTML: noHTML})
				want := []Block{
					Paragraph{Content: []Inline{Text{"Intro:"}}},
					Paragraph{Content: []Inline{Link{URL: tc.url, Content: []Inline{Text{tc.label}}}}},
				}
				if !reflect.DeepEqual(doc.Blocks, want) {
					t.Errorf("got  %#v\nwant %#v", doc.Blocks, want)
				}
			})
		}
	}

	// Non-tag angle constructs must not start a Type 7 HTML block or scan as
	// inline HTML, so they stay literal text and the next line parses as Markdown.
	for _, invalidTag := range []string{"<foo.bar>", "<foo/bar>", "<a=b>", "</foo:bar>", "</foo.bar>"} {
		for _, noHTML := range []bool{false, true} {
			name := "not-html-block/" + invalidTag
			if noHTML {
				name += "/NoHTML"
			}
			t.Run(name, func(t *testing.T) {
				doc := ParseWith(invalidTag+"\n*em*", Options{NoHTML: noHTML})
				want := []Block{
					Paragraph{Content: []Inline{Text{invalidTag + " "}, Emphasis{[]Inline{Text{"em"}}}}},
				}
				if !reflect.DeepEqual(doc.Blocks, want) {
					t.Errorf("got  %#v\nwant %#v", doc.Blocks, want)
				}
			})
		}
	}

	// Valid Type 6 and Type 7 HTML blocks stay HTML blocks: subsequent lines
	// before a blank line are kept verbatim, and NoHTML renders them literally.
	htmlBlockCases := []string{
		"<div>\n*raw*",
		"<custom-tag>\n*raw*",
		`<custom-tag class="x">` + "\n*raw*",
		"<custom-tag/>\n*raw*",
		"<custom-tag />\n*raw*",
		"</custom-tag>\n*raw*",
	}
	for _, src := range htmlBlockCases {
		t.Run("html-block/"+src, func(t *testing.T) {
			doc := ParseWith(src, Options{NoHTML: true})
			want := []Block{
				Paragraph{Content: []Inline{Text{src}}},
			}
			if !reflect.DeepEqual(doc.Blocks, want) {
				t.Errorf("got  %#v\nwant %#v", doc.Blocks, want)
			}
		})
	}
}

func TestMDXTagNames(t *testing.T) {
	mdx := Options{MDX: true}
	if got, want := ParseWith(`<svg:rect x="1"/>`, mdx).Blocks, []Block{
		Custom{Name: "svg:rect", Attributes: map[string]string{"x": "1"}},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("namespace block: got %#v\nwant %#v", got, want)
	}
	if got, want := ParseWith("Intro <Foo.Bar/> text", mdx).Blocks, []Block{
		Paragraph{Content: []Inline{Text{"Intro "}, Custom{Name: "foo.bar"}, Text{" text"}}},
	}; !reflect.DeepEqual(got, want) {
		t.Errorf("member inline: got %#v\nwant %#v", got, want)
	}
	for _, src := range []string{"<https://example.com>", "<mailto:user@example.com>", "<user@example.com>"} {
		doc := ParseWith(src, mdx)
		if len(doc.Blocks) != 1 {
			t.Errorf("%s: got %#v, want one paragraph with a link", src, doc.Blocks)
			continue
		}
		if p, ok := doc.Blocks[0].(Paragraph); !ok || len(p.Content) != 1 {
			t.Errorf("%s: got %#v, want one paragraph with a link", src, doc.Blocks)
		} else if _, ok := p.Content[0].(Link); !ok {
			t.Errorf("%s: got %#v, want a link", src, p.Content[0])
		}
	}
}

func TestCJKFriendlyEmphasisFlanking(t *testing.T) {
	cases := []struct {
		name      string
		src       string
		streaming bool
		want      []Block
	}{
		{
			name: "cjk-colon-inside-bold",
			src:  "**验证：**通过",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}, Text{"通过"}}}},
		},
		{
			name: "cjk-period-inside-bold",
			src:  "**结论。**下一步",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"结论。"}}}, Text{"下一步"}}}},
		},
		{
			name: "cjk-punct-inside-ascii-outside",
			src:  "**验证：**OK",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}, Text{"OK"}}}},
		},
		{
			name: "ascii-punct-inside-cjk-outside",
			src:  "**foo:**通过",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"foo:"}}}, Text{"通过"}}}},
		},
		{
			name: "cjk-parens-around-bold",
			src:  "中文**（重点）**说明",
			want: []Block{Paragraph{Content: []Inline{Text{"中文"}, Strong{Content: []Inline{Text{"（重点）"}}}, Text{"说明"}}}},
		},
		{
			name: "ascii-alnum-before-cjk-parens-bold",
			src:  "v2**（推荐）**说明",
			want: []Block{Paragraph{Content: []Inline{Text{"v2"}, Strong{Content: []Inline{Text{"（推荐）"}}}, Text{"说明"}}}},
		},
		{
			name: "ascii-parens-between-cjk",
			src:  "查看**(重要)**说明",
			want: []Block{Paragraph{Content: []Inline{Text{"查看"}, Strong{Content: []Inline{Text{"(重要)"}}}, Text{"说明"}}}},
		},
		{
			name: "curly-quotes-between-cjk",
			src:  "这是**“重要”**内容",
			want: []Block{Paragraph{Content: []Inline{Text{"这是"}, Strong{Content: []Inline{Text{"“重要”"}}}, Text{"内容"}}}},
		},
		{
			name: "cpp-followed-by-cjk",
			src:  "**C++**语言",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"C++"}}}, Text{"语言"}}}},
		},
		{
			name: "multiple-cjk-bold-runs",
			src:  "**A：**B，**C：**D",
			want: []Block{Paragraph{Content: []Inline{
				Strong{Content: []Inline{Text{"A："}}},
				Text{"B，"},
				Strong{Content: []Inline{Text{"C："}}},
				Text{"D"},
			}}},
		},
		{
			name: "cjk-italic",
			src:  "*验证：*通过",
			want: []Block{Paragraph{Content: []Inline{Emphasis{Content: []Inline{Text{"验证："}}}, Text{"通过"}}}},
		},
		{
			name: "cjk-bold-italic",
			src:  "***验证：***通过",
			want: []Block{Paragraph{Content: []Inline{Emphasis{Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}}}, Text{"通过"}}}},
		},
		{
			name: "cjk-strikethrough",
			src:  "~~验证：~~通过",
			want: []Block{Paragraph{Content: []Inline{Strikethrough{Content: []Inline{Text{"验证："}}}, Text{"通过"}}}},
		},
		{
			name: "japanese-brackets-and-katakana-middle-dot",
			src:  "**「重要」**です、**テスト・**確認",
			want: []Block{Paragraph{Content: []Inline{
				Strong{Content: []Inline{Text{"「重要」"}}},
				Text{"です、"},
				Strong{Content: []Inline{Text{"テスト・"}}},
				Text{"確認"},
			}}},
		},
		{
			name: "korean-hangul",
			src:  "**확인:**통과",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"확인:"}}}, Text{"통과"}}}},
		},
		{
			name: "heading-list-table-link-contexts",
			src: "# **验证：**标题\n\n- **列表：**项\n\n| 列 |\n|---|\n| **表：**值 |\n\n[**验证：**通过](https://example.com)",
			want: []Block{
				Heading{Level: 1, Anchor: "验证标题", Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}, Text{"标题"}}},
				List{Items: []ListItem{{Children: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"列表："}}}, Text{"项"}}}}}}},
				Table{
					Align: []ColumnAlign{AlignNone},
					Head:  []TableCell{{Content: []Inline{Text{"列"}}}},
					Rows:  [][]TableCell{{{Content: []Inline{Strong{Content: []Inline{Text{"表："}}}, Text{"值"}}}}},
				},
				Paragraph{Content: []Inline{Link{URL: "https://example.com", Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}, Text{"通过"}}}}},
			},
		},
		{
			name:      "streaming-cjk-bold",
			src:       "**验证：**通",
			streaming: true,
			want:      []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"验证："}}}, Text{"通"}}}},
		},
		// Whitespace & underscore boundaries that must stay literal.
		{
			name: "space-before-closer-stays-literal",
			src:  "**验证： **通过",
			want: []Block{Paragraph{Content: []Inline{Text{"**验证： **通过"}}}},
		},
		{
			name: "space-after-opener-stays-literal",
			src:  "** 验证：**通过",
			want: []Block{Paragraph{Content: []Inline{Text{"** 验证：**通过"}}}},
		},
		{
			name: "ideographic-space-stays-literal",
			src:  "**\u3000验证**",
			want: []Block{Paragraph{Content: []Inline{Text{"**\u3000验证**"}}}},
		},
		{
			name: "underscore-intraword-with-cjk-stays-literal",
			src:  "中文_foo_bar",
			want: []Block{Paragraph{Content: []Inline{Text{"中文_foo_bar"}}}},
		},
		{
			name: "underscore-cjk-punct-intraword-stays-literal",
			src:  "_验证：_通过",
			want: []Block{Paragraph{Content: []Inline{Text{"_验证：_通过"}}}},
		},
		// Pure ASCII / Western CommonMark lock-in cases.
		{
			name: "ascii-colon-inside-no-space-stays-literal",
			src:  "**foo:**bar",
			want: []Block{Paragraph{Content: []Inline{Text{"**foo:**bar"}}}},
		},
		{
			name: "ascii-parens-italic-stays-literal",
			src:  "a*(b)*c",
			want: []Block{Paragraph{Content: []Inline{Text{"a*(b)*c"}}}},
		},
		{
			name: "ascii-parens-bold-stays-literal",
			src:  "a**(b)**c",
			want: []Block{Paragraph{Content: []Inline{Text{"a**(b)**c"}}}},
		},
		{
			name: "ascii-snake-case-stays-literal",
			src:  "foo_bar_baz",
			want: []Block{Paragraph{Content: []Inline{Text{"foo_bar_baz"}}}},
		},
		{
			name: "ascii-double-underscore-intraword-stays-literal",
			src:  "foo__bar__baz",
			want: []Block{Paragraph{Content: []Inline{Text{"foo__bar__baz"}}}},
		},
		{
			name: "ascii-straight-quotes-intraword-stays-literal",
			src:  `foo**"bar"**baz`,
			want: []Block{Paragraph{Content: []Inline{Text{`foo**"bar"**baz`}}}},
		},
		{
			name: "western-curly-quotes-intraword-stays-literal",
			src:  "foo**“bar”**baz",
			want: []Block{Paragraph{Content: []Inline{Text{"foo**“bar”**baz"}}}},
		},
		{
			name: "ascii-isolated-stars-stay-literal",
			src:  "a * b * c\n\na** **b\n\n**foo **bar",
			want: []Block{
				Paragraph{Content: []Inline{Text{"a * b * c"}}},
				Paragraph{Content: []Inline{Text{"a** **b"}}},
				Paragraph{Content: []Inline{Text{"**foo **bar"}}},
			},
		},
		{
			name: "ascii-colon-inside-with-space-is-bold",
			src:  "**foo:** bar",
			want: []Block{Paragraph{Content: []Inline{Strong{Content: []Inline{Text{"foo:"}}}, Text{" bar"}}}},
		},
		{
			name: "ascii-star-intraword-is-italic",
			src:  "foo*bar*baz",
			want: []Block{Paragraph{Content: []Inline{Text{"foo"}, Emphasis{Content: []Inline{Text{"bar"}}}, Text{"baz"}}}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := ParseWith(tc.src, Options{Streaming: tc.streaming})
			if !reflect.DeepEqual(doc.Blocks, tc.want) {
				t.Errorf("ParseWith(%q, streaming=%v)\n got %#v\nwant %#v", tc.src, tc.streaming, doc.Blocks, tc.want)
			}
		})
	}
}
