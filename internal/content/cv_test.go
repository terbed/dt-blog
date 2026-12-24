package content_test

import (
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/content"
	"terbe.dev/site/internal/cv"
)

func loadCV(entries string) (cv.CV, error) {
	files := site()
	files["cv.yaml"] = &fstest.MapFile{Data: []byte("name: D\nheadline: H\nemail: d@e.f\n" + entries)}
	loaded, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	return loaded.CV, err
}

const job = "experience:\n  - role: R\n    organization: O\n    summary: S.\n"

const degree = "education:\n  - degree: D\n    institution: I\n    location: L\n"

func TestPositionsKeepTheirPeriodAndEmphasis(t *testing.T) {
	resume, err := loadCV("experience:\n  - role: R\n    organization: O\n    start: \"2017-08\"\n    end: present\n    summary: Did **good** work at [home](https://h.me).\n")
	if err != nil {
		t.Fatal(err)
	}
	position := resume.Experience[0]
	if position.Period.String() != "2017-08 – now" {
		t.Errorf("got %s", position.Period)
	}
	if len(position.Summary) != 5 || !position.Summary[1].Strong || position.Summary[3].URL != "https://h.me" {
		t.Errorf("got %+v", position.Summary)
	}
}

func TestCVTextIsSetLikeAPost(t *testing.T) {
	resume, err := loadCV("experience:\n  - role: Dan's\n    organization: O\n    start: \"2017\"\n    end: present\n    summary: 'I''ve read \"**this**\" at \"[home](https://h.me/a--b)\"...'\n")
	if err != nil {
		t.Fatal(err)
	}
	position := resume.Experience[0]
	if position.Role != "Dan’s" || position.Summary.String() != "I’ve read “this” at “home”…" {
		t.Errorf("got %q and %q", position.Role, position.Summary)
	}
	if !position.Summary[1].Strong || position.Summary[3].URL != "https://h.me/a--b" {
		t.Errorf("got %+v", position.Summary)
	}
}

func TestSkillsAreOrderedByLevelButDoNotExposeIt(t *testing.T) {
	resume, err := loadCV("skills:\n  - group: G\n    items:\n      - {name: Go, level: 65}\n      - {name: Rust, level: 80}\n      - {name: MLOps, level: 65}\n")
	if err != nil {
		t.Fatal(err)
	}
	items := resume.Skills[0].Items
	if items[0] != "Rust" || items[1] != "Go" || items[2] != "MLOps" {
		t.Errorf("got %v", items)
	}
}

func TestCVMistakes(t *testing.T) {
	t.Run("a period that runs backwards", func(t *testing.T) {
		_, err := loadCV("experience:\n  - role: R\n    organization: O\n    start: \"2017\"\n    end: \"2016\"\n    summary: S.\n")
		assertFails(t, err, `cv.yaml:1: experience entry 1 (R) ends in 2016`)
	})
	t.Run("a period with an unreadable start", func(t *testing.T) {
		_, err := loadCV("experience:\n  - role: R\n    organization: O\n    start: spring\n    end: present\n")
		assertFails(t, err, "cv.yaml:7: ")
	})
	t.Run("a month nobody has heard of", func(t *testing.T) {
		_, err := loadCV("publications:\n  - title: T\n    date: spring\n")
		assertFails(t, err, "cv.yaml:6: ")
	})
	t.Run("markup the CV cannot carry into plain text", func(t *testing.T) {
		_, err := loadCV("experience:\n  - role: R\n    organization: O\n    start: \"2017\"\n    end: \"2018\"\n    summary: Used `go`.\n")
		assertFails(t, err, "cv.yaml:9: ")
	})
}

func TestIncompleteCVEntries(t *testing.T) {
	t.Run("a position without a role", func(t *testing.T) {
		_, err := loadCV("experience:\n  - organization: O\n    start: \"2017\"\n    end: present\n    summary: S.\n")
		assertFails(t, err, "cv.yaml:1: experience entry 1 has no role")
	})
	t.Run("a role that is a list", func(t *testing.T) {
		_, err := loadCV("experience:\n  - role: [a, b]\n    organization: O\n    start: \"2017\"\n    end: present\n    summary: S.\n")
		assertFails(t, err, "cv.yaml:5: ")
	})
	t.Run("a summary that is a list", func(t *testing.T) {
		_, err := loadCV("experience:\n  - role: R\n    organization: O\n    start: \"2017\"\n    end: present\n    summary: [a, b]\n")
		assertFails(t, err, "cv.yaml:9: ")
	})
	t.Run("a position without a start", func(t *testing.T) {
		_, err := loadCV(job + "    end: present\n")
		assertFails(t, err, "cv.yaml:1: experience entry 1 (R) has no start")
	})
	t.Run("a position without an end", func(t *testing.T) {
		_, err := loadCV(job + "    start: \"2017\"\n")
		assertFails(t, err, "cv.yaml:1: experience entry 1 (R) has no end")
	})
	t.Run("a degree without dates", func(t *testing.T) {
		_, err := loadCV(degree)
		assertFails(t, err, "cv.yaml:1: education entry 1 (D) has no start")
	})
	t.Run("the second degree without an institution", func(t *testing.T) {
		_, err := loadCV(degree + "    start: \"2017\"\n    end: \"2021\"\n  - degree: E\n    location: L\n    start: \"2013\"\n    end: \"2017\"\n")
		assertFails(t, err, "cv.yaml:1: education entry 2 (E) has no institution")
	})
	t.Run("a publication without a date", func(t *testing.T) {
		_, err := loadCV("publications:\n  - title: T\n    authors: [A]\n    journal: J\n    doi: 10.1/a\n")
		assertFails(t, err, "cv.yaml:1: publications entry 1 (T) has no date")
	})
	t.Run("a conference without an event", func(t *testing.T) {
		_, err := loadCV("conferences:\n  - title: T\n    authors: [A]\n    date: \"2020\"\n")
		assertFails(t, err, "cv.yaml:1: conferences entry 1 (T) has no event")
	})
}
