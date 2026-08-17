package library

import (
	"strings"
	"testing"
)

func TestTheShelf(t *testing.T) {
	if got := strings.Join(Names(), ","); got != "blocks8,plain,satin5,twill13sink,twill22,twill22bad" {
		t.Fatalf("drafts=%q", got)
	}
	for _, name := range Names() {
		held := Of(name)
		if held == nil {
			t.Fatalf("%s is listed but not on the shelf", name)
		}
		if held.Name != name {
			t.Fatalf("%s calls itself %s", name, held.Name)
		}
		if held.About == "" || held.Text == "" {
			t.Fatalf("%s has nothing in it", name)
		}
	}
	if Of("  TWILL22  ") == nil {
		t.Fatalf("the name should be read without regard to case or space")
	}
	if Of("nosuch") != nil {
		t.Fatalf("a draft that is not there came back as something")
	}
}

func TestEveryDraftReadsBackExceptTheMistypedOne(t *testing.T) {
	for _, name := range Names() {
		d, err := Load(name)
		if name == "twill22bad" {
			if err == nil {
				t.Fatalf("the mistyped draft was accepted")
			}
			if !strings.Contains(err.Error(), "treadle 3 moves all 4 shafts") {
				t.Fatalf("the mistyped draft gave %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if d.Ends() == 0 || d.Picks() == 0 {
			t.Fatalf("%s has %d ends and %d picks", name, d.Ends(), d.Picks())
		}
		if d.Shafts() < 2 || d.Treadles() < 2 {
			t.Fatalf("%s has %d shafts and %d treadles", name, d.Shafts(), d.Treadles())
		}
		for _, shaft := range d.Threading() {
			if shaft < 1 || shaft > d.Shafts() {
				t.Fatalf("%s threads an end on shaft %d", name, shaft)
			}
		}
		for _, treadle := range d.Treadling() {
			if treadle < 1 || treadle > d.Treadles() {
				t.Fatalf("%s uses treadle %d", name, treadle)
			}
		}
	}
}

func TestTheShelfCoversWhatTheToolHasToHandle(t *testing.T) {
	plain, err := Load("plain")
	if err != nil {
		t.Fatalf("load plain: %v", err)
	}
	if plain.Coloured() {
		t.Fatalf("plain weave is the undyed draft and should carry no colour order")
	}
	twill, err := Load("twill22")
	if err != nil {
		t.Fatalf("load twill22: %v", err)
	}
	if !twill.Coloured() {
		t.Fatalf("the twill should carry both colour orders")
	}
	sink, err := Load("twill13sink")
	if err != nil {
		t.Fatalf("load twill13sink: %v", err)
	}
	if sink.Shed().String() != "sinking" {
		t.Fatalf("twill13sink should be written for a sinking shed, got %s", sink.Shed())
	}
	rising := 0
	for _, name := range Names() {
		d, err := Load(name)
		if err != nil {
			continue
		}
		if d.Shed().String() == "rising" {
			rising++
		}
	}
	if rising != 4 {
		t.Fatalf("%d rising-shed drafts, want 4", rising)
	}
}

func TestLoadNamesTheAlternativesWhenItCannotFindOne(t *testing.T) {
	_, err := Load("herringbone")
	if err == nil {
		t.Fatalf("a draft that is not there was loaded")
	}
	for _, want := range []string{"herringbone", "twill22", "satin5", "plain"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}
}

func TestCatalogue(t *testing.T) {
	text := Catalogue()
	for _, name := range Names() {
		if !strings.Contains(text, name) {
			t.Fatalf("the catalogue does not list %s:\n%s", name, text)
		}
		if !strings.Contains(text, Of(name).About) {
			t.Fatalf("the catalogue does not say what %s is:\n%s", name, text)
		}
	}
}
