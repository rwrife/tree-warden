package persona

import (
	"fmt"

	"github.com/rwrife/tree-warden/internal/model"
)

type Voice string

const (
	Warden   Voice = "warden"
	Drill    Voice = "drill-sergeant"
	Ranger   Voice = "park-ranger"
	FilmNoir Voice = "film-noir"
)

type sayings struct {
	fresh, idling, abandoned, unknown, empty string
}

var voices = map[Voice]sayings{
	Warden: {
		fresh:     "Fresh growth. Don't trample it.",
		idling:    "It's been quiet here. Too quiet.",
		abandoned: "This tree has been left to rot.",
		unknown:   "Can't judge a tree I can't inspect.",
		empty:     "Only the main tree stands watch. The rest of the forest is suspiciously quiet.",
	},
	Drill: {
		fresh:     "Worktree is fresh. Keep it moving.",
		idling:    "This worktree is losing pace. Pick it up.",
		abandoned: "This worktree has been abandoned. Clear it out.",
		unknown:   "Status unavailable. Get eyes on this worktree.",
		empty:     "One worktree on duty. Stay sharp.",
	},
	Ranger: {
		fresh:     "New growth is thriving. Let it grow.",
		idling:    "This trail has gone quiet. Check back soon.",
		abandoned: "This tree is ready for careful clearing.",
		unknown:   "The conditions here are unknown. Tread carefully.",
		empty:     "Just the old growth remains. A peaceful forest for now.",
	},
	FilmNoir: {
		fresh:     "Fresh tracks. The case is still alive.",
		idling:    "The trail's gone cold, but I'm not closing the file.",
		abandoned: "This branch skipped town and never looked back.",
		unknown:   "No prints, no answers. This one's a mystery.",
		empty:     "One tree left standing. The rest vanished into the fog.",
	},
}

var names = []Voice{Warden, Drill, Ranger, FilmNoir}

func Parse(name string) (Voice, error) {
	if name == "" {
		return Warden, nil
	}
	voice := Voice(name)
	if _, ok := voices[voice]; !ok {
		return "", fmt.Errorf("unknown persona %q (choose %s, %s, %s, or %s)", name, Warden, Drill, Ranger, FilmNoir)
	}
	return voice, nil
}

func Names() []Voice { return append([]Voice(nil), names...) }

func (v Voice) ForVerdict(verdict model.Verdict) string {
	s, ok := voices[v]
	if !ok {
		s = voices[Warden]
	}
	switch verdict {
	case model.Fresh:
		return s.fresh
	case model.Idling:
		return s.idling
	case model.Abandoned:
		return s.abandoned
	default:
		return s.unknown
	}
}

func (v Voice) Empty() string {
	s, ok := voices[v]
	if !ok {
		s = voices[Warden]
	}
	return s.empty
}
