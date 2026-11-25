package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

type (
	entity struct {
		Entity          string
		Table           string
		FK              string
		LikesTable      string
		MediaTable      string
		KeyType         string
		ParentTable     string
		OwnerColumn     string
		AnonymousColumn string
		MediaDir        string
	}

	family struct {
		Name     string
		Template string
		Suffix   string
		Entities []entity
	}

	binding struct {
		entity
		Recv        string
		FKField     string
		TargetField string
	}
)

var families = []family{
	{
		Name:     "comments",
		Template: "comments",
		Suffix:   "Comment",
		Entities: []entity{
			{Entity: "Fanfic", Table: "fanfic_comments", FK: "fanfic_id", LikesTable: "fanfic_comment_likes", MediaTable: "fanfic_comment_media", KeyType: "uuid.UUID", ParentTable: "fanfics", OwnerColumn: "user_id", AnonymousColumn: "anonymous", MediaDir: "fanfics"},
			{Entity: "FanficChapter", Table: "fanfic_chapter_comments", FK: "chapter_id", LikesTable: "fanfic_chapter_comment_likes", MediaTable: "fanfic_chapter_comment_media", KeyType: "uuid.UUID", ParentTable: "fanfic_chapter_authors", OwnerColumn: "user_id", AnonymousColumn: "anonymous", MediaDir: "fanfics"},
			{Entity: "Universe", Table: "universe_comments", FK: "category_id", LikesTable: "universe_comment_likes", MediaTable: "universe_comment_media", KeyType: "uuid.UUID", ParentTable: "universe_owners", OwnerColumn: "user_id", AnonymousColumn: "FALSE", MediaDir: "universes"},
			{Entity: "LorePage", Table: "lore_page_comments", FK: "lore_page_id", LikesTable: "lore_page_comment_likes", MediaTable: "lore_page_comment_media", KeyType: "uuid.UUID", ParentTable: "lore_page_owners", OwnerColumn: "user_id", AnonymousColumn: "FALSE", MediaDir: "universes"},
			{Entity: "Character", Table: "character_comments", FK: "character_id", LikesTable: "character_comment_likes", MediaTable: "character_comment_media", KeyType: "uuid.UUID", ParentTable: "characters", OwnerColumn: "owner_id", AnonymousColumn: "FALSE", MediaDir: "characters"},
			{Entity: "Announcement", Table: "announcement_comments", FK: "announcement_id", LikesTable: "announcement_comment_likes", MediaTable: "announcement_comment_media", KeyType: "uuid.UUID", ParentTable: "announcements", OwnerColumn: "author_id", AnonymousColumn: "FALSE", MediaDir: "announcements"},
			{Entity: "Suggestion", Table: "suggestion_comments", FK: "suggestion_id", LikesTable: "suggestion_comment_likes", MediaTable: "suggestion_comment_media", KeyType: "uuid.UUID", ParentTable: "suggestions", OwnerColumn: "author_id", AnonymousColumn: "FALSE", MediaDir: "suggestions"},
		},
	},
	{
		Name:     "views",
		Template: "views",
		Suffix:   "View",
		Entities: []entity{
			{Entity: "Fanfic", Table: "fanfic_views", FK: "fanfic_id"},
		},
	},
	{
		Name:     "owned",
		Template: "owned",
		Suffix:   "Owned",
		Entities: []entity{
			{Entity: "Fanfic", Table: "fanfics"},
		},
	},
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fail(err)
	}

	tmplDir := filepath.Join(root, "internal", "dao", "queries", "templates")
	genDir := filepath.Join(root, "internal", "dao", "queries", "gen")

	if err := os.RemoveAll(genDir); err != nil {
		fail(err)
	}

	if err := os.MkdirAll(genDir, 0o750); err != nil {
		fail(err)
	}

	for _, old := range mustGlob(filepath.Join(root, "internal", "dao", "*_bind_gen.go")) {
		if err := os.Remove(old); err != nil {
			fail(err)
		}
	}

	total := 0
	for _, f := range families {
		sqlPath := filepath.Join(tmplDir, f.Template+".sql.tmpl")
		sqlTmpl, err := template.ParseFiles(sqlPath)
		if err != nil {
			fail(err)
		}

		bindPath := filepath.Join(tmplDir, f.Template+"_bind.go.tmpl")
		bindTmpl, bindErr := template.ParseFiles(bindPath)

		for _, e := range f.Entities {
			writeRendered(sqlTmpl, e, filepath.Join(genDir, f.Name+"_"+e.Table+".sql"), false)

			if bindErr != nil {
				continue
			}

			b := binding{
				entity:      e,
				Recv:        lowerFirst(e.Entity) + f.Suffix + "Querier",
				FKField:     fkField(e.FK),
				TargetField: targetField(e.KeyType),
			}

			writeRendered(bindTmpl, b, filepath.Join(root, "internal", "dao", f.Name+"_"+e.Table+"_bind_gen.go"), true)
			total++
		}
	}

	fmt.Printf("expanded %d families, %d bindings\n", len(families), total)
}

func writeRendered(t *template.Template, data any, path string, gofmtIt bool) {
	var out strings.Builder
	if err := t.Execute(&out, data); err != nil {
		fail(err)
	}

	body := []byte(out.String())
	if gofmtIt {
		formatted, err := format.Source(body)
		if err != nil {
			fail(fmt.Errorf("format %s: %w", path, err))
		}

		body = formatted
	}

	if err := os.WriteFile(path, body, 0o600); err != nil {
		fail(err)
	}
}

func mustGlob(pattern string) []string {
	matches, err := filepath.Glob(pattern)
	if err != nil {
		fail(err)
	}

	return matches
}

func lowerFirst(s string) string {
	return strings.ToLower(s[:1]) + s[1:]
}

func fkField(fk string) string {
	if fk == "" {
		return ""
	}

	var out strings.Builder
	for p := range strings.SplitSeq(fk, "_") {
		switch p {
		case "id":
			out.WriteString("ID")
		case "oc":
			out.WriteString("Oc")
		default:
			out.WriteString(strings.ToUpper(p[:1]) + p[1:])
		}
	}

	return out.String()
}

func targetField(keyType string) string {
	if keyType == "string" {
		return "Key"
	}

	return "ID"
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "expand:", err)
	os.Exit(1)
}
