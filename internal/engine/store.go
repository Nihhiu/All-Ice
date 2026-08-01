package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	contentDir string
	game       GameConfig
	stages     map[string]Stage
}

func LoadStore(contentDir string) (*Store, error) {
	gamePath := filepath.Join(contentDir, "game.json")
	game := GameConfig{}
	if err := loadJSON(gamePath, &game); err != nil {
		return nil, fmt.Errorf("load game.json: %w", err)
	}

	if game.StartingStageID == "" {
		return nil, fmt.Errorf("game.json missing startingStageId")
	}

	stageFiles, err := filepath.Glob(filepath.Join(contentDir, "stages", "*.json"))
	if err != nil {
		return nil, fmt.Errorf("list stage files: %w", err)
	}

	stages := map[string]Stage{}
	slugMap := map[string]string{} // urlSlug -> stageId
	for _, file := range stageFiles {
		stage := Stage{}
		if err := loadJSON(file, &stage); err != nil {
			return nil, fmt.Errorf("load stage file %s: %w", filepath.Base(file), err)
		}

		if stage.StageID == "" {
			return nil, fmt.Errorf("stage file %s missing stageId", filepath.Base(file))
		}

		if stage.URLSlug == "" {
			return nil, fmt.Errorf("stage file %s missing urlSlug", filepath.Base(file))
		}

		if _, exists := stages[stage.StageID]; exists {
			return nil, fmt.Errorf("duplicated stageId: %s", stage.StageID)
		}

		if existingID, exists := slugMap[stage.URLSlug]; exists {
			return nil, fmt.Errorf("duplicated urlSlug: %s (stageId %s and %s)", stage.URLSlug, existingID, stage.StageID)
		}

		slugMap[stage.URLSlug] = stage.StageID
		stages[stage.StageID] = stage
	}

	if len(stages) == 0 {
		return nil, fmt.Errorf("no stage files found under %s", filepath.Join(contentDir, "stages"))
	}

	if _, ok := stages[game.StartingStageID]; !ok {
		return nil, fmt.Errorf("startingStageId %s not found", game.StartingStageID)
	}

	return &Store{
		contentDir: contentDir,
		game:       game,
		stages:     stages,
	}, nil
}

func (s *Store) Game() GameConfig {
	return s.game
}

func (s *Store) Stage(stageID string) (Stage, bool) {
	stage, ok := s.stages[stageID]
	return stage, ok
}

type StageMetadata struct {
	StageID string `json:"stageId"`
	URLSlug string `json:"urlSlug"`
	Title   string `json:"title"`
}

func (s *Store) StagesMetadata() []StageMetadata {
	result := make([]StageMetadata, 0, len(s.stages))
	for _, stage := range s.stages {
		result = append(result, StageMetadata{
			StageID: stage.StageID,
			URLSlug: stage.URLSlug,
			Title:   stage.Title,
		})
	}
	return result
}

func loadJSON(path string, out any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(raw, out); err != nil {
		return err
	}

	return nil
}
