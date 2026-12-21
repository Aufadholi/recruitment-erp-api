package jobposting

const (
	StatusDraft     = "DRAFT"
	StatusPublished = "PUBLISHED"
	StatusClosed    = "CLOSED"
	StatusArchived  = "ARCHIVED"
)

var allowedTransitions = map[string][]string{
	StatusDraft:     {StatusPublished, StatusArchived},
	StatusPublished: {StatusClosed, StatusDraft, StatusArchived},
	StatusClosed:    {StatusPublished, StatusArchived},
	StatusArchived:  {StatusDraft},
}

func CanTransition(from, to string) bool {
	if from == to {
		return false
	}

	targets, ok := allowedTransitions[from]
	if !ok {
		return false
	}

	for _, allowed := range targets {
		if allowed == to {
			return true
		}
	}
	return false

}
