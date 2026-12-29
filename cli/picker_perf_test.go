package main

import "testing"

func TestPickerRefreshesAfterFilterEdits(t *testing.T) {
	p := picker{choices: []choice{{label: "one"}, {label: "Two", description: "고래"}}}
	p.press(key{name: keyDown})
	want(t, p.current, 1)
	p.press(key{name: keyText, text: "WO 고래"})
	want(t, p.current, 0)
	want(t, len(p.matching()), 1)
	want(t, p.matching()[0], 1)
	p.press(key{name: keyText, text: "x"})
	want(t, len(p.matching()), 0)
	p.press(key{name: keyDeleteToStart})
	want(t, len(p.matching()), 2)
}

func BenchmarkPickerNavigation(b *testing.B) {
	for _, query := range []string{"", "project"} {
		b.Run("filter="+query, func(b *testing.B) {
			p := picker{choices: make([]choice, 10000)}
			for i := range p.choices {
				p.choices[i] = choice{label: "12-30 01:01 · 12345678", description: "~/Project · 세션 재개와 메모리 최적화"}
			}
			p.typed.text = []rune(query)
			p.matching()
			b.ReportAllocs()
			for b.Loop() {
				p.press(key{name: keyDown})
				p.press(key{name: keyUp})
			}
		})
	}
}
