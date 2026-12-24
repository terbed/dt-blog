package typst

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
)

type order struct {
	key    string
	source string
	number string
}

var tagPattern = regexp.MustCompile(`\s*#tag\("([^"]*)"\)`)

func newOrder(source string, display bool) (order, error) {
	tags := tagPattern.FindAllStringSubmatch(source, -1)
	source = strings.TrimSpace(tagPattern.ReplaceAllString(source, ""))
	placed := order{source: "$" + source + "$"}
	if display {
		placed.source = "$\n" + source + "\n$"
	}
	switch {
	case len(tags) > 1:
		return order{}, errors.New("an equation block can carry one #tag; split it into several blocks")
	case len(tags) == 1 && !display:
		return order{}, errors.New("#tag only works in display maths")
	case len(tags) == 1:
		placed.number = tags[0][1]
	}
	sum := sha256.Sum256([]byte(helpers + placed.source))
	placed.key = hex.EncodeToString(sum[:12])
	return placed, nil
}
