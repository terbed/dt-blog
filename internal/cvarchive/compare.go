package cvarchive

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
)

var (
	streamPattern = regexp.MustCompile(`(?s)stream\n(.*?)\nendstream`)
	lengthPattern = regexp.MustCompile(`/Length \d+`)
	offsetTable   = []byte("\nxref\n")
)

// samePages ignores how the streams were compressed: another Go release may
// deflate the same page differently, which must not fail a deploy.
func samePages(one, other []byte) bool {
	return bytes.Equal(one, other) || bytes.Equal(inflated(one), inflated(other))
}

func inflated(pdf []byte) []byte {
	objects, _, _ := bytes.Cut(pdf, offsetTable)
	objects = streamPattern.ReplaceAllFunc(objects, func(stream []byte) []byte {
		reader, err := zlib.NewReader(bytes.NewReader(streamPattern.FindSubmatch(stream)[1]))
		if err != nil {
			return stream
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			return stream
		}
		return content
	})
	return lengthPattern.ReplaceAll(objects, nil)
}
