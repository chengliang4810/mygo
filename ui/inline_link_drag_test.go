package ui

import (
	"strings"
	"testing"
)

func TestDragSelectionStartingInsideInlineLink(t *testing.T) {
	const url = "https://example.com/guide"
	tt := NewTester(func() {
		Column().Selectable().Children(func() {
			RichText(func() {
				Text("Read ")
				Link("the guide", url)
			}).Label("paragraph")
			Text("Next paragraph.")
		})
	}, 320, 180)
	paragraph, ok := tt.Find("paragraph")
	if !ok {
		t.Fatal("rich text missing")
	}
	tn := tt.e.ext[tt.find("paragraph")].widget.(*textNode)
	layout := tt.e.shape(tn.id, paragraph.W)
	x, y, height := layout.Caret(7)
	start := Point{paragraph.X + x, paragraph.Y + y + height/2}
	tt.ClickAt(start)
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != url {
		t.Fatalf("click opened %v", got)
	}
	tt.Drag(start, textAt(t, tt, "Next paragraph.", 8))
	if got := copied(tt); !strings.Contains(got, "guide\nNext par") {
		t.Fatalf("drag across a link copied %q", got)
	}
	if got := tt.OpenedURLs(); len(got) != 1 {
		t.Fatalf("drag also opened %v", got)
	}
}
