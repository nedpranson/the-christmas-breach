package level

import (
	"fmt"
	"io/fs"

	"github.com/nedpranson/the-christmas-breach/core/assert"
	"github.com/nedpranson/the-christmas-breach/templates"
)

func story(id int) string {
	return readContent("challenges", id)
}

func hint(id int) string {
	return readContent("hints", id)
}

func readContent(kind string, id int) string {
	name := fmt.Sprintf("%s/%02d.html", kind, id)
	content, err := fs.ReadFile(templates.Content, name)
	assert.NoError(err, "missing level content "+name)

	return string(content)
}
