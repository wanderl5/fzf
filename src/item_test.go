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
		if result != "id1 alice" {
			t.Errorf("Expected 'id1 alice', got '%s'", result)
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

func TestBuildItemTransformerVisibleMode(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice" {
			t.Errorf("Visible mode: Expected 'alice', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "dev" {
			t.Errorf("Visible mode: Expected 'dev', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "1,2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice dev" {
			t.Errorf("Visible mode: Expected 'alice dev', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerRawMode(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "raw:1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "id1" {
			t.Errorf("Raw mode: Expected 'id1', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "raw:2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice" {
			t.Errorf("Raw mode: Expected 'alice', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "raw:1,2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "id1 alice" {
			t.Errorf("Raw mode: Expected 'id1 alice', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerTemplateWithNth(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "{2}: {3}", "--accept-nth", "1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice:" {
			t.Errorf("Template with-nth visible mode: Expected 'alice:', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "{2}: {3}", "--accept-nth", "2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "dev" {
			t.Errorf("Template with-nth visible mode: Expected 'dev', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "{2}: {3}", "--accept-nth", "raw:1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "id1" {
			t.Errorf("Template with-nth raw mode: Expected 'id1', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerVisibleVsRawComparison(t *testing.T) {
	index := 0
	input := "id1 alice dev manager"
	item := Item{text: util.ToChars([]byte(input))}

	{
		optsVisible := defaultOptions()
		parseOptions(&index, optsVisible, []string{"--with-nth", "2,3,4", "--accept-nth", "1"})
		transformerVisible := buildItemTransformer(optsVisible)
		resultVisible := transformerVisible(&item)

		optsRaw := defaultOptions()
		parseOptions(&index, optsRaw, []string{"--with-nth", "2,3,4", "--accept-nth", "raw:1"})
		transformerRaw := buildItemTransformer(optsRaw)
		resultRaw := transformerRaw(&item)

		if resultVisible != "alice" {
			t.Errorf("Visible mode: Expected 'alice', got '%s'", resultVisible)
		}
		if resultRaw != "id1" {
			t.Errorf("Raw mode: Expected 'id1', got '%s'", resultRaw)
		}
		if resultVisible == resultRaw {
			t.Errorf("Visible and raw mode should produce different results")
		}
	}

	{
		optsVisible := defaultOptions()
		parseOptions(&index, optsVisible, []string{"--with-nth", "2,3,4", "--accept-nth", "-1"})
		transformerVisible := buildItemTransformer(optsVisible)
		resultVisible := transformerVisible(&item)

		optsRaw := defaultOptions()
		parseOptions(&index, optsRaw, []string{"--with-nth", "2,3,4", "--accept-nth", "raw:-1"})
		transformerRaw := buildItemTransformer(optsRaw)
		resultRaw := transformerRaw(&item)

		if resultVisible != "manager" {
			t.Errorf("Visible mode negative index: Expected 'manager', got '%s'", resultVisible)
		}
		if resultRaw != "manager" {
			t.Errorf("Raw mode negative index: Expected 'manager', got '%s'", resultRaw)
		}
	}
}

func TestBuildItemTransformerNoWithNth(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		optsVisible := defaultOptions()
		parseOptions(&index, optsVisible, []string{"--accept-nth", "1"})
		transformerVisible := buildItemTransformer(optsVisible)
		resultVisible := transformerVisible(&item)

		optsRaw := defaultOptions()
		parseOptions(&index, optsRaw, []string{"--accept-nth", "raw:1"})
		transformerRaw := buildItemTransformer(optsRaw)
		resultRaw := transformerRaw(&item)

		if resultVisible != "id1" {
			t.Errorf("No with-nth, visible mode: Expected 'id1', got '%s'", resultVisible)
		}
		if resultRaw != "id1" {
			t.Errorf("No with-nth, raw mode: Expected 'id1', got '%s'", resultRaw)
		}
		if resultVisible != resultRaw {
			t.Errorf("Without --with-nth, visible and raw mode should be equivalent")
		}
	}

	{
		optsVisible := defaultOptions()
		parseOptions(&index, optsVisible, []string{"--accept-nth", "2"})
		transformerVisible := buildItemTransformer(optsVisible)
		resultVisible := transformerVisible(&item)

		optsRaw := defaultOptions()
		parseOptions(&index, optsRaw, []string{"--accept-nth", "raw:2"})
		transformerRaw := buildItemTransformer(optsRaw)
		resultRaw := transformerRaw(&item)

		if resultVisible != "alice" {
			t.Errorf("No with-nth, visible mode: Expected 'alice', got '%s'", resultVisible)
		}
		if resultRaw != "alice" {
			t.Errorf("No with-nth, raw mode: Expected 'alice', got '%s'", resultRaw)
		}
		if resultVisible != resultRaw {
			t.Errorf("Without --with-nth, visible and raw mode should be equivalent")
		}
	}
}

func TestBuildItemTransformerRangeExpressions(t *testing.T) {
	index := 0
	input := "id1 alice dev manager"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3,4", "--accept-nth", "1..2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice dev" {
			t.Errorf("Range 1..2: Expected 'alice dev', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3,4", "--accept-nth", "2.."})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "dev manager" {
			t.Errorf("Range 2..: Expected 'dev manager', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3,4", "--accept-nth", "..2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice dev" {
			t.Errorf("Range ..2: Expected 'alice dev', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerNegativeIndices(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "-1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "dev" {
			t.Errorf("Negative index -1: Expected 'dev', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "-2"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice" {
			t.Errorf("Negative index -2: Expected 'alice', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerOutOfBounds(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "3"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "" {
			t.Errorf("Out of bounds index 3: Expected empty string, got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "-3"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "" {
			t.Errorf("Out of bounds index -3: Expected empty string, got '%s'", result)
		}
	}
}

func TestBuildItemTransformerSingleField(t *testing.T) {
	index := 0
	input := "id1 alice dev"
	item := Item{text: util.ToChars([]byte(input))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2", "--accept-nth", "1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice" {
			t.Errorf("Single field: Expected 'alice', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2", "--accept-nth", "raw:1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "id1" {
			t.Errorf("Single field raw mode: Expected 'id1', got '%s'", result)
		}
	}
}

func TestBuildItemTransformerWithOrigText(t *testing.T) {
	index := 0
	orig := []byte("id1 alice dev")
	item := Item{origText: &orig, text: util.ToChars([]byte("alice dev"))}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "alice" {
			t.Errorf("With origText, visible mode: Expected 'alice', got '%s'", result)
		}
	}

	{
		opts := defaultOptions()
		parseOptions(&index, opts, []string{"--with-nth", "2,3", "--accept-nth", "raw:1"})
		transformer := buildItemTransformer(opts)
		result := transformer(&item)
		if result != "id1" {
			t.Errorf("With origText, raw mode: Expected 'id1', got '%s'", result)
		}
	}
}
