package notification

import (
	"fmt"

	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
)

const (
	LevelEntity Level = "entity"
	LevelChild  Level = "child"

	KindFanfic           Kind = "fanfic"
	KindFanficComment    Kind = Kind(spec.CommentKindFanfic)
	KindChapterComment   Kind = Kind(spec.CommentKindChapter)
	KindUniverseComment  Kind = Kind(spec.CommentKindUniverse)
	KindLorePageComment  Kind = Kind(spec.CommentKindLorePage)
	KindCharacterComment Kind = Kind(spec.CommentKindCharacter)

	KindAnnouncement        Kind = "announcement"
	KindAnnouncementComment Kind = Kind(spec.CommentKindAnnouncement)

	KindSuggestion        Kind = "suggestion"
	KindSuggestionComment Kind = Kind(spec.CommentKindSuggestion)
)

type (
	Kind  string
	Level string

	Target struct {
		Kind  Kind
		Level Level

		Path   string
		Anchor string
	}

	entry struct {
		Target
		Comment bool
	}

	catalogue struct {
		kinds        []Kind
		commentKinds []Kind
		targets      []Target
		byKind       map[Kind]Target
		commentSet   map[Kind]struct{}
	}

	Reference struct {
		Kind      Kind
		EntityID  uuid.UUID
		ChildID   uuid.UUID
		HideActor bool
	}
)

var (
	registry = []entry{
		{Target: Target{Kind: KindFanfic, Level: LevelEntity, Path: "/stories"}},
		{Target: Target{Kind: KindFanficComment, Level: LevelChild, Path: "/stories", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindChapterComment, Level: LevelChild, Path: "/chapters", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindUniverseComment, Level: LevelChild, Path: "/universes", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindLorePageComment, Level: LevelChild, Path: "/lore", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindCharacterComment, Level: LevelChild, Path: "/characters", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindAnnouncement, Level: LevelEntity, Path: "/announcements"}},
		{Target: Target{Kind: KindAnnouncementComment, Level: LevelChild, Path: "/announcements", Anchor: "comment"}, Comment: true},
		{Target: Target{Kind: KindSuggestion, Level: LevelEntity, Path: "/suggestions"}},
		{Target: Target{Kind: KindSuggestionComment, Level: LevelChild, Path: "/suggestions", Anchor: "comment"}, Comment: true},
	}

	registered = indexRegistry(registry)
)

func indexRegistry(entries []entry) catalogue {
	out := catalogue{
		kinds:      make([]Kind, 0, len(entries)),
		targets:    make([]Target, 0, len(entries)),
		byKind:     make(map[Kind]Target, len(entries)),
		commentSet: make(map[Kind]struct{}),
	}

	for _, e := range entries {
		if _, dup := out.byKind[e.Kind]; dup {
			panic("notification: duplicate registry entry for kind " + string(e.Kind))
		}

		if e.Level != LevelEntity && e.Level != LevelChild {
			panic("notification: kind " + string(e.Kind) + " declares no level")
		}

		if (e.Level == LevelChild) != (e.Anchor != "") {
			panic("notification: kind " + string(e.Kind) + " has an anchor that contradicts its level")
		}

		if e.Path == "" {
			panic("notification: kind " + string(e.Kind) + " declares no path")
		}

		if e.Comment && e.Level != LevelChild {
			panic("notification: comment kind " + string(e.Kind) + " is not a child of anything")
		}

		out.kinds = append(out.kinds, e.Kind)
		out.targets = append(out.targets, e.Target)
		out.byKind[e.Kind] = e.Target

		if e.Comment {
			out.commentKinds = append(out.commentKinds, e.Kind)
			out.commentSet[e.Kind] = struct{}{}
		}
	}

	return out
}

func Kinds() []Kind {
	return registered.kinds
}

func CommentKinds() []Kind {
	return registered.commentKinds
}

func IsCommentKind(k Kind) bool {
	_, ok := registered.commentSet[k]

	return ok
}

func Targets() []Target {
	return registered.targets
}

func TargetFor(k Kind) (Target, bool) {
	t, ok := registered.byKind[k]

	return t, ok
}

func (t Target) ReferenceType(ref Reference) string {
	base := string(t.Kind)

	if t.Level == LevelChild {
		base += ":" + ref.ChildID.String()
	}

	return base
}

func (t Target) LinkURL(ref Reference) string {
	link := t.Path + "/" + ref.EntityID.String()

	if t.Level == LevelChild {
		link += "#" + t.Anchor + "-" + ref.ChildID.String()
	}

	return link
}

func (ref Reference) Resolve() (Target, error) {
	t, ok := registered.byKind[ref.Kind]
	if !ok {
		return Target{}, fmt.Errorf("%w: %q", ErrUnknownKind, ref.Kind)
	}

	if ref.EntityID == uuid.Nil {
		return Target{}, fmt.Errorf("%w: %q needs an entity id", ErrInvalidReference, ref.Kind)
	}

	if t.Level == LevelChild && ref.ChildID == uuid.Nil {
		return Target{}, fmt.Errorf("%w: %q needs a child id", ErrInvalidReference, ref.Kind)
	}

	return t, nil
}
