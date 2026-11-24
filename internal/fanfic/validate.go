package fanfic

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/richtext"
)

func sanitiseTags(raw []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, t := range raw {
		t = strings.Join(strings.Fields(t), " ")
		lower := strings.ToLower(t)
		if t == "" || seen[lower] {
			continue
		}
		seen[lower] = true
		result = append(result, t)
	}
	return result
}

func validStatus(status string) bool {
	return status == model.FanficStatusDraft || status == statusInProgress || status == model.FanficStatusComplete
}

func checkChapterNotes(rawBefore, rawAfter string) (string, string, error) {
	before, beforeFits := richtext.Simple.Clean(rawBefore, richtext.MaxBytes)
	after, afterFits := richtext.Simple.Clean(rawAfter, richtext.MaxBytes)

	if !beforeFits || !afterFits || richtext.TextLength(before) > MaxNotesRunes || richtext.TextLength(after) > MaxNotesRunes {
		return "", "", ErrChapterNotesTooLong
	}

	return before, after, nil
}

func (s *service) validateFields(ctx context.Context, raw spec.FanficFields) (spec.FanficFields, error) {
	fields := raw
	fields.Title = strings.TrimSpace(raw.Title)
	summary, summaryFits := richtext.Simple.Clean(raw.Summary, richtext.MaxBytes)
	notes, notesFits := richtext.Simple.Clean(raw.Notes, richtext.MaxBytes)
	fields.Summary = summary
	fields.Notes = notes

	if fields.Title == "" {
		return fields, ErrEmptyTitle
	}
	if utf8.RuneCountInString(fields.Title) > MaxTitleRunes {
		return fields, ErrTitleTooLong
	}
	if !summaryFits || richtext.TextLength(fields.Summary) > MaxSummaryRunes {
		return fields, ErrSummaryTooLong
	}
	if !notesFits || richtext.TextLength(fields.Notes) > MaxNotesRunes {
		return fields, ErrNotesTooLong
	}

	fields.CoverCaption = strings.TrimSpace(raw.CoverCaption)

	fields.Rating = strings.TrimSpace(raw.Rating)
	if fields.Rating == "" {
		fields.Rating = DefaultRating
	}
	if !ValidRatings[fields.Rating] {
		return fields, ErrInvalidRating
	}

	fields.Visibility = strings.TrimSpace(raw.Visibility)
	if fields.Visibility == "" {
		fields.Visibility = DefaultVisibility
	}
	if !ValidVisibility[fields.Visibility] {
		return fields, ErrInvalidVisibility
	}

	fields.Status = strings.TrimSpace(raw.Status)
	if !validStatus(fields.Status) {
		return fields, ErrInvalidStatus
	}

	fields.Language = strings.TrimSpace(raw.Language)
	if fields.Language == "" {
		fields.Language = DefaultLanguage
	}

	languages, err := s.fanficRepo.GetLanguages(ctx)
	if err != nil {
		return fields, err
	}
	if !slices.ContainsFunc(languages, func(l model.Language) bool { return l.Code == fields.Language }) {
		return fields, ErrInvalidLanguage
	}

	return fields, nil
}

func validateWarnings(raw []string) ([]string, error) {
	if len(raw) == 0 {
		return []string{warningNotChosen}, nil
	}

	seen := make(map[string]bool, len(raw))
	warnings := make([]string, 0, len(raw))
	for _, w := range raw {
		if !ValidWarnings[w] {
			return nil, ErrInvalidWarning
		}
		if seen[w] {
			continue
		}
		seen[w] = true
		warnings = append(warnings, w)
	}

	if seen[warningNoneApply] && len(warnings) > 1 {
		return nil, ErrWarningConflict
	}

	return warnings, nil
}

func (s *service) validateGenres(ctx context.Context, raw []string) ([]string, error) {
	genres := make([]string, 0, len(raw))
	if len(raw) == 0 {
		return genres, nil
	}

	known, err := s.fanficRepo.GetGenres(ctx)
	if err != nil {
		return nil, err
	}

	for _, g := range raw {
		if !slices.Contains(known, g) {
			return nil, ErrUnknownGenre
		}
		if !slices.Contains(genres, g) {
			genres = append(genres, g)
		}
	}

	return genres, nil
}

func (s *service) validateTags(ctx context.Context, raw []string) ([]string, error) {
	tags := sanitiseTags(raw)
	if len(tags) > MaxTags {
		return nil, ErrTooManyTags
	}

	for _, t := range tags {
		if utf8.RuneCountInString(t) > MaxFanficTagRunes {
			return nil, ErrTagTooLong
		}
	}

	if len(tags) > 0 {
		if err := s.contentFilter.Check(ctx, tags...); err != nil {
			return nil, err
		}
	}

	return tags, nil
}

func sanitiseBody(raw string) (string, richtext.PictureSort, error) {
	cleaned, fits := richtext.Rich.Clean(raw, maxBodyBytes)
	if !fits {
		return "", richtext.PictureSort{}, ErrBodyTooLong
	}

	body, pictures := richtext.SortPictures(cleaned, IsStoryImage)

	return body, pictures, nil
}
