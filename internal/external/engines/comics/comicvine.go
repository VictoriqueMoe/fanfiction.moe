package comics

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/config"
	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"
)

type (
	comicVine struct {
		*util.Source

		client   *httpclient.Client
		settings settings.Service
	}

	vineResource struct {
		path   string
		fields string
	}

	vineCredit struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}

	vineDetail struct {
		Name    string       `json:"name"`
		Aliases string       `json:"aliases"`
		Deck    string       `json:"deck"`
		Friends []vineCredit `json:"character_friends"`
		Enemies []vineCredit `json:"character_enemies"`
		Members []vineCredit `json:"characters"`
		Image   struct {
			MediumURL string `json:"medium_url"`
		} `json:"image"`
	}

	vineReply struct {
		Error      string         `json:"error"`
		StatusCode int            `json:"status_code"`
		Results    jsontext.Value `json:"results"`
	}
)

const (
	vineURL     = "https://comicvine.gamespot.com/api/"
	vineSource  = "comicvine"
	vineTimeout = time.Minute
	vineAgent   = "fanfiction.moe/1.0 (https://fanfiction.moe)"
	vineGap     = 18 * time.Second

	vineCharacterPrefix = "4005"
	vineVolumePrefix    = "4050"
	vineTeamPrefix      = "4060"

	vineHTTPRateLimited = 420
	vineOK              = 1
	vineNotFound        = 101
	vineRateLimited     = 107
	vineNoResults       = "[]"
)

var (
	vineResources = map[string]vineResource{
		vineCharacterPrefix: {path: "character", fields: "name,aliases,character_friends,character_enemies"},
		vineVolumePrefix:    {path: "volume", fields: "characters"},
		vineTeamPrefix:      {path: "team", fields: "characters"},
	}

	vineDetails = vineResource{path: "character", fields: "deck,image"}

	vineItem      = regexp.MustCompile(`^(4005|4050|4060)-[1-9][0-9]*$`)
	vineCharacter = regexp.MustCompile(`^[1-9][0-9]*$`)
)

func newComicVine(settingsSvc settings.Service, gap time.Duration, options ...httpclient.Option) *comicVine {
	return &comicVine{Source: util.NewSource(vineSource, gap), client: httpclient.New(vineTimeout, options...), settings: settingsSvc}
}

func (c *comicVine) apiKey(ctx context.Context) string {
	return c.settings.Get(ctx, config.SettingComicVineAPIKey)
}

func usableVineID(candidates []string) (string, bool) {
	usable := slices.DeleteFunc(slices.Clone(candidates), func(id string) bool { return !vineItem.MatchString(id) })
	if len(usable) == 0 {
		return "", false
	}

	return slices.Min(usable), true
}

func (c *comicVine) cast(ctx context.Context, id string) ([]spec.ExternalCharacter, error) {
	prefix, _, _ := strings.Cut(id, "-")

	detail, err := c.detail(ctx, "cast", vineResources[prefix], id)
	if err != nil || detail == nil {
		return nil, err
	}

	var cast []spec.ExternalCharacter
	if name := strings.TrimSpace(detail.Name); name != "" {
		_, number, _ := strings.Cut(id, "-")
		cast = append(cast, spec.ExternalCharacter{Source: vineSource, SourceID: number, Name: name, Aliases: aliasesOf(detail.Aliases)})
	}

	seen := map[string]bool{}
	for _, character := range cast {
		seen[character.SourceID] = true
	}

	for _, credit := range slices.Concat(detail.Friends, detail.Enemies, detail.Members) {
		sourceID, name := strconv.Itoa(credit.ID), strings.TrimSpace(credit.Name)
		if seen[sourceID] || name == "" {
			continue
		}

		seen[sourceID] = true
		cast = append(cast, spec.ExternalCharacter{Source: vineSource, SourceID: sourceID, Name: name, Aliases: []string{}})
	}

	return cast, nil
}

func aliasesOf(raw string) []string {
	aliases := []string{}
	for line := range strings.SplitSeq(raw, "\n") {
		if alias := strings.TrimSpace(line); alias != "" {
			aliases = append(aliases, alias)
		}
	}

	return aliases
}

func (c *comicVine) characterDetails(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	details := make([]spec.ExternalCharacterDetails, 0, len(ids))
	for _, id := range ids {
		if !vineCharacter.MatchString(id) {
			continue
		}

		detail, err := c.detail(ctx, "character details", vineDetails, vineCharacterPrefix+"-"+id)
		if err != nil {
			return nil, err
		}
		if detail == nil {
			continue
		}

		details = append(details, spec.ExternalCharacterDetails{SourceID: id, Description: strings.TrimSpace(detail.Deck), ImageURL: detail.Image.MediumURL})
	}

	return details, nil
}

func (c *comicVine) detail(ctx context.Context, name string, resource vineResource, id string) (*vineDetail, error) {
	apiKey := c.apiKey(ctx)
	if apiKey == "" {
		return nil, fmt.Errorf("%w: %w", engine.ErrUnavailable, errVineNoKey)
	}

	var detail *vineDetail
	if err := c.Call(ctx, name, func(ctx context.Context) error {
		resp, err := c.client.Do(ctx, httpclient.Request{
			Method: http.MethodGet,
			URL:    vineURL + resource.path + "/" + id + "/",
			Query:  url.Values{"api_key": []string{apiKey}, "format": []string{"json"}, "field_list": []string{resource.fields}},
			Header: http.Header{"Accept": []string{"application/json"}, "User-Agent": []string{vineAgent}},
		})
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusOK:
		case http.StatusNotFound:
			return nil
		case vineHTTPRateLimited:
			return &httpclient.StatusError{StatusCode: http.StatusTooManyRequests, Header: resp.Header}
		default:
			return &httpclient.StatusError{StatusCode: resp.StatusCode, Header: resp.Header}
		}

		var reply vineReply
		if err := json.UnmarshalRead(resp.Body, &reply); err != nil {
			return fmt.Errorf("unreadable answer: %w", err)
		}

		switch reply.StatusCode {
		case vineOK:
		case vineNotFound:
			return nil
		case vineRateLimited:
			return &httpclient.StatusError{StatusCode: http.StatusTooManyRequests, Header: resp.Header}
		default:
			return fmt.Errorf("%w: %s", errVineRefused, reply.Error)
		}

		if string(reply.Results) == vineNoResults {
			return nil
		}

		found := &vineDetail{}
		if err := json.Unmarshal(reply.Results, found); err != nil {
			return fmt.Errorf("unreadable answer: %w", err)
		}
		detail = found

		return nil
	}); err != nil {
		return nil, err
	}

	return detail, nil
}
