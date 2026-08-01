package engine

type GameConfig struct {
	GameID            string            `json:"gameId"`
	Title             string            `json:"title"`
	IntroMessage      string            `json:"introMessage"`
	StartingStageID   string            `json:"startingStageId"`
	CompletionMessage string            `json:"completionMessage"`
	IncorrectMessage  string            `json:"incorrectMessage"`
	CloseMessage      string            `json:"closeMessage"`
	RouteMappings     map[string]string `json:"routeMappings"`
}

type Stage struct {
	StageID         string   `json:"stageId"`
	Title           string   `json:"title"`
	URLSlug         string   `json:"urlSlug"`
	DisplayOnly     bool     `json:"displayOnly"`
	MediaReferences []string `json:"mediaReferences"`
	HiddenMessages  []string `json:"hiddenMessages"`
	Puzzles         []Puzzle `json:"puzzles"`
	NextStageID     string   `json:"nextStageId"`
	OnEnterActions  []Action `json:"onEnterActions"`
}

type Puzzle struct {
	PuzzleID        string           `json:"puzzleId"`
	Type            string           `json:"type"`
	Question        string           `json:"question"`
	MediaReferences []string         `json:"mediaReferences"`
	HiddenMessages  []string         `json:"hiddenMessages"`
	CaseSensitive   bool             `json:"caseSensitive"`
	TrimWhitespace  bool             `json:"trimWhitespace"`
	CorrectAnswers  []AnswerPattern  `json:"correctAnswers"`
	PartialAnswers  []PartialAnswer  `json:"partialAnswers"`
	OnCorrect       []Action         `json:"onCorrect"`
	OnIncorrect     []Action         `json:"onIncorrect"`
}

type AnswerPattern struct {
	Value   string `json:"value"`
	IsRegex bool   `json:"isRegex"`
}

type PartialAnswer struct {
	Pattern string `json:"pattern"`
	IsRegex bool   `json:"isRegex"`
	Message string `json:"message"`
}

type Action struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	URL      string `json:"url"`
	StageID  string `json:"stageId"`
	PuzzleID string `json:"puzzleId"`
	DelayMs  int    `json:"delayMs"`
}
