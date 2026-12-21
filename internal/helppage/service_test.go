package helppage

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPage_ReturnsThePageNamedByItsSlug(t *testing.T) {
	// given
	svc := NewService(fstest.MapFS{"about.md": {Data: []byte("# About")}})

	// when
	text, err := svc.Page("about")

	// then
	require.NoError(t, err)
	assert.Equal(t, "# About", string(text))
}

func TestPage_FindsNothingForAnUnknownOrUnsafeSlug(t *testing.T) {
	// given
	svc := NewService(fstest.MapFS{"about.md": {Data: []byte("# About")}, "inner/secret.md": {Data: []byte("no")}})

	for _, slug := range []string{"", "missing", "about.md", "inner/secret", `inner\secret`, ".."} {
		t.Run(slug, func(t *testing.T) {
			// when
			_, err := svc.Page(slug)

			// then
			assert.ErrorIs(t, err, ErrNotFound)
		})
	}
}
