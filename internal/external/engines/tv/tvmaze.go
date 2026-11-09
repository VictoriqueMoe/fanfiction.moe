package tv

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model/spec"
)

type (
	tvmaze struct {
		*util.Source

		client *httpclient.Client
	}

	tvmazeImage struct {
		Medium string `json:"medium"`
	}

	tvmazeCharacter struct {
		ID    int          `json:"id"`
		Name  string       `json:"name"`
		Image *tvmazeImage `json:"image"`
	}

	tvmazeCredit struct {
		Character tvmazeCharacter `json:"character"`
		Self      bool            `json:"self"`
	}

	tvmazeAka struct {
		Name string `json:"name"`
	}

	tvmazeShow struct {
		ID        int      `json:"id"`
		Name      string   `json:"name"`
		Type      string   `json:"type"`
		Language  string   `json:"language"`
		Genres    []string `json:"genres"`
		Status    string   `json:"status"`
		Premiered string   `json:"premiered"`
		Weight    int      `json:"weight"`
		Embedded  struct {
			Cast []tvmazeCredit `json:"cast"`
			Akas []tvmazeAka    `json:"akas"`
		} `json:"_embedded"`
	}
)

const (
	tvmazeURL     = "https://api.tvmaze.com"
	tvmazeSource  = "tvmaze"
	tvmazeTimeout = time.Minute
	tvmazeAgent   = "fanfiction.moe/1.0 (https://fanfiction.moe)"
	tvmazeGap     = 500 * time.Millisecond
)

var (
	numericID = regexp.MustCompile(`^[1-9][0-9]*$`)
)

func newTvmaze(gap time.Duration, options ...httpclient.Option) *tvmaze {
	return &tvmaze{Source: util.NewSource(tvmazeSource, gap), client: httpclient.New(tvmazeTimeout, options...)}
}

func (t *tvmaze) page(ctx context.Context, page int) ([]tvmazeShow, bool, error) {
	for {
		var shows []tvmazeShow

		found, err := t.get(ctx, "show list", tvmazeURL+"/shows", url.Values{"page": []string{strconv.Itoa(page)}}, &shows)
		if _, limited := errors.AsType[*engine.RateLimitedError](err); limited {
			continue
		}

		return shows, found, err
	}
}

func (t *tvmaze) show(ctx context.Context, id string) (*tvmazeShow, error) {
	var show tvmazeShow

	found, err := t.get(ctx, "show", tvmazeURL+"/shows/"+id, url.Values{"embed[]": []string{"cast", "akas"}}, &show)
	if err != nil || !found {
		return nil, err
	}

	return &show, nil
}

func (t *tvmaze) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	details := make([]spec.ExternalCharacterDetails, 0, len(ids))
	for _, id := range ids {
		if !numericID.MatchString(id) {
			continue
		}

		var character tvmazeCharacter

		found, err := t.get(ctx, "character", tvmazeURL+"/characters/"+id, nil, &character)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}

		detail := spec.ExternalCharacterDetails{SourceID: id}
		if character.Image != nil {
			detail.ImageURL = character.Image.Medium
		}

		details = append(details, detail)
	}

	return details, nil
}

func (t *tvmaze) get(ctx context.Context, name, address string, query url.Values, out any) (bool, error) {
	found := false
	err := t.Call(ctx, name, func(ctx context.Context) error {
		resp, err := t.client.Do(ctx, httpclient.Request{
			Method: http.MethodGet,
			URL:    address,
			Query:  query,
			Header: http.Header{"Accept": []string{"application/json"}, "User-Agent": []string{tvmazeAgent}},
		})
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound {
			return nil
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
