package fzf

import (
	"testing"

	"github.com/junegunn/fzf/src/util"
)

func TestStringPtr(t *testing.T) {
	orig := []byte("\x1b[34mfoo")
	text := []byte("\x1b[34mbar")
	item := Item{origText: &orig, text: util.ToChars(text)}
	if item.AsString(true) != "foo" || item.AsString(false) != string(orig) {
		t.Fail()
	}
	if item.AsString(true) != "foo" {
		t.Fail()
	}
	item.origText = nil
	if item.AsString(true) != string(text) || item.AsString(false) != string(text) {
		t.Fail()
	}
}

func TestAcceptNthVisible(t *testing.T) {
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	withNthRanges, _ := splitNth("2,3")

	{
		acceptNthFn, _ := nthTransformer("1")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice" {
			t.Errorf("Expected 'alice', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "dev" {
			t.Errorf("Expected 'dev', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("1,2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice dev" {
			t.Errorf("Expected 'alice dev', got '%s'", result)
		}
	}
}

func TestAcceptNthVisibleNegativeIndex(t *testing.T) {
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	withNthRanges, _ := splitNth("2,3")

	{
		acceptNthFn, _ := nthTransformer("-1")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "dev" {
			t.Errorf("Expected 'dev', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("-2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice" {
			t.Errorf("Expected 'alice', got '%s'", result)
		}
	}
}

func TestAcceptNthVisibleRange(t *testing.T) {
	input := "id1 alice dev manager"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	withNthRanges, _ := splitNth("2,3,4")

	{
		acceptNthFn, _ := nthTransformer("1..2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice dev " {
			t.Errorf("Expected 'alice dev ', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("2..")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "dev manager" {
			t.Errorf("Expected 'dev manager', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("..2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice dev " {
			t.Errorf("Expected 'alice dev ', got '%s'", result)
		}
	}
}

func TestAcceptNthVisibleOutOfBounds(t *testing.T) {
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	withNthRanges, _ := splitNth("2,3")

	{
		acceptNthFn, _ := nthTransformer("3")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "" {
			t.Errorf("Expected empty string, got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("-3")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "" {
			t.Errorf("Expected empty string, got '%s'", result)
		}
	}
}

func TestAcceptNthVisibleSingleField(t *testing.T) {
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	withNthRanges, _ := splitNth("2")

	{
		acceptNthFn, _ := nthTransformer("1")
		fn := acceptNthFn(delimiter)
		result := item.acceptNthVisible(false, delimiter, fn, withNthRanges)
		if result != "alice" {
			t.Errorf("Expected 'alice', got '%s'", result)
		}
	}
}

func TestAcceptNthRaw(t *testing.T) {
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}
	delimiter := Delimiter{}

	{
		acceptNthFn, _ := nthTransformer("1")
		fn := acceptNthFn(delimiter)
		result := item.acceptNth(false, delimiter, fn)
		if result != "id1" {
			t.Errorf("Expected 'id1', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNth(false, delimiter, fn)
		if result != "alice" {
			t.Errorf("Expected 'alice', got '%s'", result)
		}
	}

	{
		acceptNthFn, _ := nthTransformer("1,2")
		fn := acceptNthFn(delimiter)
		result := item.acceptNth(false, delimiter, fn)
		if result != "id1 alice " {
			t.Errorf("Expected 'id1 alice ', got '%s'", result)
		}
	}
}

func TestAcceptNthModeParsing(t *testing.T) {
	index := 0

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--accept-nth", "1"})
		if opts.AcceptNthMode != AcceptNthVisible {
			t.Errorf("Expected AcceptNthVisible, got %v", opts.AcceptNthMode)
		}
		if opts.AcceptNthExpr != "1" {
			t.Errorf("Expected '1', got '%s'", opts.AcceptNthExpr)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--accept-nth", "visible:1"})
		if opts.AcceptNthMode != AcceptNthVisible {
			t.Errorf("Expected AcceptNthVisible, got %v", opts.AcceptNthMode)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--accept-nth", "raw:1"})
		if opts.AcceptNthMode != AcceptNthRaw {
			t.Errorf("Expected AcceptNthRaw, got %v", opts.AcceptNthMode)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--accept-nth", "visible:1,2"})
		if opts.AcceptNthMode != AcceptNthVisible {
			t.Errorf("Expected AcceptNthVisible, got %v", opts.AcceptNthMode)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--accept-nth", "raw:1..3"})
		if opts.AcceptNthMode != AcceptNthRaw {
			t.Errorf("Expected AcceptNthRaw, got %v", opts.AcceptNthMode)
		}
	}
}

func TestWithNthRangesParsing(t *testing.T) {
	index := 0

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3"})
		if len(opts.WithNthRanges) != 2 {
			t.Errorf("Expected 2 ranges, got %d", len(opts.WithNthRanges))
		}
		if opts.WithNthRanges[0].begin != 2 || opts.WithNthRanges[0].end != 2 {
			t.Errorf("Expected range (2,2), got (%d,%d)", opts.WithNthRanges[0].begin, opts.WithNthRanges[0].end)
		}
		if opts.WithNthRanges[1].begin != 3 || opts.WithNthRanges[1].end != 3 {
			t.Errorf("Expected range (3,3), got (%d,%d)", opts.WithNthRanges[1].begin, opts.WithNthRanges[1].end)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2..3"})
		if len(opts.WithNthRanges) != 1 {
			t.Errorf("Expected 1 range, got %d", len(opts.WithNthRanges))
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "{2}: {3}"})
		if opts.WithNthRanges != nil {
			t.Errorf("Expected nil WithNthRanges for template syntax, got %v", opts.WithNthRanges)
		}
	}
}
