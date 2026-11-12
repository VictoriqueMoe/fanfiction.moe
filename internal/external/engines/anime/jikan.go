package anime

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/logger"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"
)

type (
	jikanCredit struct {
		Character struct {
			MalID int    `json:"mal_id"`
			Name  string `json:"name"`
		} `json:"character"`
		Role string `json:"role"`
	}

	jikanCast struct {
		Data []jikanCredit `json:"data"`
	}

	jikanDates struct {
		Prop struct {
			From struct {
				Year int `json:"year"`
			} `json:"from"`
		} `json:"prop"`
	}

	jikanGenre struct {
		Name string `json:"name"`
	}

	jikanTitle struct {
		Data struct {
			Title          string       `json:"title"`
			TitleEnglish   string       `json:"title_english"`
			TitleJapanese  string       `json:"title_japanese"`
			TitleSynonyms  []string     `json:"title_synonyms"`
			Members        int          `json:"members"`
			Status         string       `json:"status"`
			Rating         string       `json:"rating"`
			Aired          jikanDates   `json:"aired"`
			Published      jikanDates   `json:"published"`
			ExplicitGenres []jikanGenre `json:"explicit_genres"`
		} `json:"data"`
	}

	jikanCharacter struct {
		Data struct {
			About  string `json:"about"`
			Images struct {
				Jpg struct {
					ImageURL string `json:"image_url"`
				} `json:"jpg"`
			} `json:"images"`
		} `json:"data"`
	}

	jikan struct {
		*util.Source

		client   *httpclient.Client
		settings settings.Service
	}
)

const (
	jikanSource       = "jikan"
	malSource         = "myanimelist"
	malIDPrefix       = "mal:"
	jikanTimeout      = time.Minute
	mainRole          = "Main"
	jikanHentaiRating = "Rx - Hentai"
	hentaiGenre       = "Hentai"
	malNoVoiceActors  = "No voice actors have been added to this character."
)

var (
	releasingStatuses = []string{"Currently Airing", "Not yet aired", "Publishing", "Not yet published"}
)

func newJikan(settingsSvc settings.Service, options ...httpclient.Option) *jikan {
	return &jikan{Source: util.NewSource(jikanSource, 0), client: httpclient.New(jikanTimeout, options...), settings: settingsSvc}
}

func (j *jikan) address(ctx context.Context) string {
	return strings.TrimRight(strings.TrimSpace(j.settings.Get(ctx, config.SettingJikanURL)), "/")
}

func malNumber(id string) (int, bool) {
	number, err := strconv.Atoi(id)

	return number, err == nil && number > 0
}

func malName(raw string) string {
	name := strings.Join(strings.Fields(raw), " ")

	last, first, reversed := strings.Cut(name, ", ")
	if !reversed || first == "" {
		return name
	}

	return first + " " + last
}

func (j *jikan) fillCasts(ctx context.Context, kind model.ExternalKind, ids []string, entries []spec.ExternalEntry) []spec.ExternalEntry {
	base := j.address(ctx)
	if base == "" {
		return entries
	}

	returned := make(map[string]int, len(entries))
	for i, entry := range entries {
		returned[entry.ExternalID] = i
	}

	for _, id := range ids {
		if _, ok := malNumber(id); !ok {
			continue
		}

		at, fromAnilist := returned[id]
		if fromAnilist && len(entries[at].Characters) > 0 {
			continue
		}

		if fromAnilist {
			cast, err := j.cast(ctx, base, kind, id)
			if err != nil {
				logger.Ctx(ctx).Warn().Err(err).Str("kind", string(kind)).Str("external_id", id).Msg("MyAnimeList casts left out of this batch")

				return entries
			}

			entries[at].Characters = cast
			continue
		}

		entry, err := j.entry(ctx, base, kind, id)
		if err != nil {
			logger.Ctx(ctx).Warn().Err(err).Str("kind", string(kind)).Str("external_id", id).Msg("MyAnimeList casts left out of this batch")

			return entries
		}
		if entry != nil {
			entries = append(entries, *entry)
		}
	}

	return entries
}

func (j *jikan) cast(ctx context.Context, base string, kind model.ExternalKind, id string) ([]spec.ExternalCharacter, error) {
	var answer jikanCast
	if _, err := j.get(ctx, base, "cast", fmt.Sprintf("/%s/%s/characters", kind, id), &answer); err != nil {
		return nil, err
	}

	credits := slices.Clone(answer.Data)
	slices.SortStableFunc(credits, func(a, b jikanCredit) int {
		return cmp.Compare(rolePosition(a.Role), rolePosition(b.Role))
	})

	characters := make([]spec.ExternalCharacter, 0, len(credits))
	seen := map[int]bool{}
	for _, credit := range credits {
		name := malName(credit.Character.Name)
		if name == "" || credit.Character.MalID <= 0 || seen[credit.Character.MalID] {
			continue
		}
		seen[credit.Character.MalID] = true

		characters = append(characters, spec.ExternalCharacter{
			Source:   malSource,
			SourceID: malIDPrefix + strconv.Itoa(credit.Character.MalID),
			Name:     name,
			Aliases:  []string{},
		})
	}

	return characters, nil
}

func rolePosition(role string) int {
	if role == mainRole {
		return 0
	}

	return 1
}

func (j *jikan) entry(ctx context.Context, base string, kind model.ExternalKind, id string) (*spec.ExternalEntry, error) {
	var answer jikanTitle
	found, err := j.get(ctx, base, "title", fmt.Sprintf("/%s/%s", kind, id), &answer)
	if err != nil || !found {
		return nil, err
	}

	title := answer.Data
	adult := title.Rating == jikanHentaiRating || slices.ContainsFunc(title.ExplicitGenres, func(genre jikanGenre) bool { return genre.Name == hentaiGenre })
	if adult || strings.TrimSpace(title.Title) == "" {
		return nil, nil
	}

	cast, err := j.cast(ctx, base, kind, id)
	if err != nil {
		return nil, err
	}

	return &spec.ExternalEntry{
		Kind:       kind,
		ExternalID: id,
		Title:      strings.TrimSpace(title.Title),
		TitleEn:    strings.TrimSpace(title.TitleEnglish),
		TitleJa:    strings.TrimSpace(title.TitleJapanese),
		Popularity: title.Members,
		StartYear:  cmp.Or(title.Aired.Prop.From.Year, title.Published.Prop.From.Year),
		Airing:     slices.Contains(releasingStatuses, title.Status),
		Synonyms:   title.TitleSynonyms,
		Characters: cast,
	}, nil
}

func (j *jikan) characterDetails(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	details := make([]spec.ExternalCharacterDetails, 0, len(ids))
	for _, id := range ids {
		number, mal := strings.CutPrefix(id, malIDPrefix)
		if _, ok := malNumber(number); !mal || !ok {
			continue
		}

		base := j.address(ctx)
		if base == "" {
			return nil, fmt.Errorf("%w: %w", engine.ErrUnavailable, errNoJikan)
		}

		var answer jikanCharacter
		found, err := j.get(ctx, base, "character", "/characters/"+number, &answer)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}

		details = append(details, spec.ExternalCharacterDetails{SourceID: id, About: aboutHTML(answer.Data.About), ImageURL: answer.Data.Images.Jpg.ImageURL})
	}

	return details, nil
}

func aboutHTML(about string) string {
	text := strings.TrimSpace(strings.ReplaceAll(html.UnescapeString(about), "\r\n", "\n"))

	var out strings.Builder
	for paragraph := range strings.SplitSeq(text, "\n\n") {
		paragraph = strings.TrimSpace(paragraph)
		if paragraph == "" || strings.HasPrefix(paragraph, malNoVoiceActors) {
			continue
		}

		out.WriteString("<p>" + strings.ReplaceAll(html.EscapeString(paragraph), "\n", "<br>") + "</p>\n")
	}

	return out.String()
}

func (j *jikan) get(ctx context.Context, base, name, path string, out any) (bool, error) {
	found := false
	err := j.Call(ctx, name, func(ctx context.Context) error {
		resp, err := j.client.Do(ctx, httpclient.Request{
			Method: http.MethodGet,
			URL:    base + path,
			Header: http.Header{"Accept": []string{"application/json"}},
		})
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound {
			return nil
		}
		if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusTooManyRequests {
			return &httpclient.StatusError{StatusCode: http.StatusTooManyRequests, Header: resp.Header}
		}
		if resp.StatusCode != http.StatusOK {
			return &httpclient.StatusError{StatusCode: resp.StatusCode, Header: resp.Header}
		}

		if err := json.UnmarshalRead(resp.Body, out); err != nil {
			return fmt.Errorf("unreadable answer: %w", err)
		}
		found = true

		return nil
	})

	return found, err
}
