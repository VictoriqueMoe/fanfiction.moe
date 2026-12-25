package social

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalise(t *testing.T) {
	tests := []struct {
		platform Platform
		raw      string
		want     string
	}{
		{X, "", ""},
		{X, "  ", ""},
		{X, "FeatherineFAA", "FeatherineFAA"},
		{X, " @FeatherineFAA ", "FeatherineFAA"},
		{X, "https://x.com/FeatherineFAA", "FeatherineFAA"},
		{X, "https://www.x.com/FeatherineFAA/", "FeatherineFAA"},
		{X, "http://twitter.com/@FeatherineFAA?s=21", "FeatherineFAA"},
		{X, "https://mobile.twitter.com/FeatherineFAA/status/1", "FeatherineFAA"},
		{X, "HTTPS://X.com/FeatherineFAA", "FeatherineFAA"},
		{X, "x.com/FeatherineFAA", "FeatherineFAA"},
		{Bluesky, "@lamps.bsky.social", "lamps.bsky.social"},
		{Bluesky, "\u202alamps.bsky.social\u202c", "lamps.bsky.social"},
		{Bluesky, "https://bsky.app/profile/lamps.example", "lamps.example"},
		{Bluesky, "bsky.app/profile/lamps.example/post/3k", "lamps.example"},
		{Bluesky, "https://lamps.bsky.social", "lamps.bsky.social"},
		{Tumblr, "filigranka", "filigranka"},
		{Tumblr, "https://www.tumblr.com/blog/filigranka", "filigranka"},
		{Tumblr, "https://www.tumblr.com/blog/view/filigranka", "filigranka"},
		{Tumblr, "https://www.tumblr.com/filigranka/123/a-post", "filigranka"},
		{Tumblr, "https://www.tumblr.com/@filigranka", "filigranka"},
		{Tumblr, "https://filigranka.tumblr.com/", "filigranka"},
		{Tumblr, "filigranka.tumblr.com", "filigranka"},
		{GitHub, "https://github.com/VictoriqueMoe/repo", "VictoriqueMoe"},
		{GitHub, "octo_corp", "octo_corp"},
		{GitHub, "https://github.com/users/fox/projects/1", "fox"},
		{GitHub, "https://github.com/stars/fox/lists/x", "fox"},
		{Tumblr, "https://at.tumblr.com/filigranka/a-post/abc123", "filigranka"},
		{X, "home", "home"},
		{Fediverse, "https://www.threads.com/@fox", "@fox@threads.net"},
		{Fediverse, "@fox@www.threads.net", "@fox@threads.net"},
		{Fediverse, "https://a.example/profile/you?tab=a|b#top", "https://a.example/profile/you"},
		{Discord, "@Ink.Well", "ink.well"},
		{Discord, "Ink Well#0001", "Ink Well#0001"},
		{Fediverse, "fox@Mastodon.Social", "@fox@mastodon.social"},
		{Fediverse, "https://mastodon.social/@fox", "@fox@mastodon.social"},
		{Fediverse, "mastodon.social/@fox", "@fox@mastodon.social"},
		{Fediverse, "https://mastodon.social/@fox/112233", "@fox@mastodon.social"},
		{Fediverse, "https://mastodon.social/@fox@fedi.example", "@fox@fedi.example"},
		{Fediverse, "https://Pleroma.example/users/Fox", "https://pleroma.example/users/Fox"},
	}

	for _, tt := range tests {
		t.Run(string(tt.platform)+" "+tt.raw, func(t *testing.T) {
			// when
			got, err := Normalise(tt.platform, tt.raw)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)

			again, err := Normalise(tt.platform, got)
			require.NoError(t, err)
			assert.Equal(t, got, again)
		})
	}
}

func TestNormalise_Refuses(t *testing.T) {
	tests := []struct {
		platform Platform
		raw      string
	}{
		{X, "ink well"},
		{X, "a_name_that_is_too_long"},
		{X, "https://x.com/"},
		{X, "https://x.com/home"},
		{X, "https://x.com/i/communities/1"},
		{X, "https://example.com/fox"},
		{X, "https://x.com.evil.example/fox"},
		{X, "https://x.com@evil.example/fox"},
		{X, "javascript:alert(1)"},
		{Bluesky, "lamps"},
		{Bluesky, "https://bsky.app/"},
		{Bluesky, "https://bsky.app/search"},
		{Tumblr, "not a blog"},
		{Tumblr, "https://www.tumblr.com/dashboard"},
		{Tumblr, "https://www.tumblr.com/blog"},
		{GitHub, "https://github.com/orgs/example"},
		{GitHub, "https://gitlab.com/fox"},
		{Discord, "https://discord.gg/abcdef"},
		{Discord, "discord.gg/abcdef"},
		{Discord, "discord.gg"},
		{Discord, "https://discord.com/users/123456789"},
		{X, "https://github.com/VictoriqueMoe"},
		{X, "x.com/login"},
		{GitHub, "https://github.com/pulls"},
		{Tumblr, "https://www.tumblr.com/following"},
		{Tumblr, "https://www.tumblr.com/blog/view"},
		{Tumblr, "https://assets.tumblr.com/x"},
		{Fediverse, "https://www.youtube.com/@fox"},
		{Fediverse, "@fox@tiktok.com"},
		{Fediverse, "https://www.instagram.com/fox"},
		{Fediverse, "https://a.example/channel/foo[1]"},
		{Fediverse, "@fox"},
		{Fediverse, "https://mastodon.social"},
		{Fediverse, "https://x.com/fox"},
		{Fediverse, "https://filigranka.tumblr.com/about"},
		{Fediverse, "https://mastodon.social@evil.example/users/fox"},
		{Fediverse, "javascript:alert(1)"},
		{Fediverse, "https://localhost/@fox"},
		{Fediverse, "https://127.0.0.1/users/fox"},
	}

	for _, tt := range tests {
		t.Run(string(tt.platform)+" "+tt.raw, func(t *testing.T) {
			// when
			_, err := Normalise(tt.platform, tt.raw)

			// then
			require.Equal(t, InvalidError{Platform: tt.platform}, err)
			assert.NotEmpty(t, err.Error())
		})
	}
}
