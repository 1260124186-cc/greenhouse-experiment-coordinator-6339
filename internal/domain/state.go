package domain

import "strings"

type State string

const (
	Draft     State = "draft"
	Running   State = "running"
	Reviewing State = "reviewing"
	Closed    State = "closed"
)

func (s State) String() string { return string(s) }

func ParseState(value string) (State, error) {
	normalized := State(strings.ToLower(strings.TrimSpace(value)))
	switch normalized {
	case Draft, Running, Reviewing, Closed:
		return normalized, nil
	default:
		return "", Invalid("state", "state must be draft, running, reviewing, or closed")
	}
}

func (s State) CanStart() bool   { return s == Draft }
func (s State) CanObserve() bool { return s == Running }
func (s State) CanReview() bool  { return s == Running || s == Reviewing }
func (s State) CanClose() bool   { return s == Reviewing }

func Transition(from State, event string) (State, error) {
	switch event {
	case "start":
		if from.CanStart() {
			return Running, nil
		}
	case "review":
		if from.CanReview() {
			return Reviewing, nil
		}
	case "close":
		if from.CanClose() {
			return Closed, nil
		}
	}
	return "", Forbidden("cannot " + event + " experiment while it is " + from.String())
}

func StateLabel(s State) string {
	switch s {
	case Draft:
		return "drafting"
	case Running:
		return "collecting observations"
	case Reviewing:
		return "ready for review"
	case Closed:
		return "archived"
	default:
		return "unknown"
	}
}
