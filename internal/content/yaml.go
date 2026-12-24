package content

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"go.yaml.in/yaml/v3"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/typography"
)

var yamlLine = regexp.MustCompile(`^(?:yaml: )?(?:line (\d+): )?(.*)$`)

func decodeYAML(file string, linesBefore int, data []byte, target any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	err := decoder.Decode(target)
	if err == nil {
		return nil
	}
	if errors.Is(err, io.EOF) {
		return fmt.Errorf("%s:%d: the YAML is empty", file, linesBefore+1)
	}
	problems := []string{err.Error()}
	var mismatch *yaml.TypeError
	if errors.As(err, &mismatch) {
		problems = mismatch.Errors
	}
	for index, problem := range problems {
		match := yamlLine.FindStringSubmatch(problem)
		line, _ := strconv.Atoi(match[1])
		problems[index] = fmt.Sprintf("%s:%d: %s", file, linesBefore+max(line, 1), match[2])
	}
	return errors.New(strings.Join(problems, "\n"))
}

func invalid(node *yaml.Node, err error) error {
	return fmt.Errorf("line %d: %w", node.Line, err)
}

type dateValue struct{ blog.Date }

func (d *dateValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if d.Date, err = blog.ParseDate(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}

type zoneValue struct{ *time.Location }

func (z *zoneValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if z.Location, err = time.LoadLocation(node.Value); err != nil || node.Value == "" || node.Value == "Local" {
		return invalid(node, fmt.Errorf("%q is not a time zone like Europe/Budapest", node.Value))
	}
	return nil
}

type monthValue struct{ cv.Month }

func (m *monthValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if m.Month, err = cv.ParseMonth(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}

func requireScalar(node *yaml.Node) error {
	if node.Kind != yaml.ScalarNode {
		return invalid(node, errors.New("expected text, not a list or a map"))
	}
	return nil
}

type proseValue string

func (p *proseValue) UnmarshalYAML(node *yaml.Node) error {
	if err := requireScalar(node); err != nil {
		return err
	}
	*p = proseValue(typography.Smarten(node.Value))
	return nil
}

type textValue struct{ cv.Text }

func (t *textValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if err := requireScalar(node); err != nil {
		return err
	}
	if t.Text, err = parseInline(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}

var tagPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type tagValue string

func (t *tagValue) UnmarshalYAML(node *yaml.Node) error {
	if !tagPattern.MatchString(node.Value) {
		return invalid(node, fmt.Errorf("tag %q is not lower-kebab-case", node.Value))
	}
	*t = tagValue(node.Value)
	return nil
}

var aliasPattern = regexp.MustCompile(`^(?:/[A-Za-z0-9._~-]+)+/?$`)

type aliasValue string

func (a *aliasValue) UnmarshalYAML(node *yaml.Node) error {
	if !aliasPattern.MatchString(node.Value) {
		return invalid(node, fmt.Errorf("alias %q is not an absolute path", node.Value))
	}
	*a = aliasValue(strings.TrimSuffix(node.Value, "/"))
	return nil
}

type statusValue struct{ blog.Status }

func (s *statusValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if s.Status, err = blog.ParseStatus(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}

type notationValue struct{ blog.Notation }

func (n *notationValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if n.Notation, err = blog.ParseNotation(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}
