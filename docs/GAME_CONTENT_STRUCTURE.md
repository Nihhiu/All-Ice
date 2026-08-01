# Game Content Structure Documentation

## Overview

The `game-content` folder contains all the configuration and assets for the ARG (Alternate Reality Game) game. It defines stages, puzzles, messages, and media routes that make up the interactive game experience.

---

## Folder Structure

```
game-content/
├── game.json                 # Main game configuration
├── stages/                   # Stage definition files
│   ├── stage_01.json
│   ├── stage_02.json
│   ├── stage_03.json
│   └── ...
└── assets/                   # Static game assets

```

---

## File Descriptions

### `game.json` - Main Game Configuration

This is the root configuration file that defines global game settings, messages, and route mappings.

**Required Fields:**
- `startingStageId` (string): The ID of the stage to load when the game starts
- `completionMessage` (string): Message shown when the player completes the entire game
- `incorrectMessage` (string): Message shown when a puzzle answer is completely wrong
- `closeMessage` (string): Message shown when a puzzle answer is close/partial match

**Optional Fields:**
- `gameId` (string): Unique identifier for the game
- `title` (string): Display title of the game
- `introMessage` (string): Message shown at game start

**Route Mappings:**
- `routeMappings` (object): Maps URL paths (like `/pista`) to files within `assets/docs/`

---

### `stages/stage_XX.json` - Stage Configuration

Each stage represents a logical section of the game with one or more puzzles. Stages are chained together to create the game flow.

**Required Fields:**
- `stageId` (string): Unique identifier (e.g., `stage_01`, `stage_02`)
- `title` (string): Human-readable stage title
- `urlSlug` (string): URL-friendly slug (lowercase, hyphens only, e.g., `cold-chamber`)

**Important Fields:**
- `displayOnly` (boolean): If `true`, this stage has no puzzles (just displays information)
- `puzzles` (array): Array of puzzle objects for this stage
- `nextStageId` (string): ID of the next stage to load after completion
- `onEnterActions` (array): Actions to trigger when stage loads
- `mediaReferences` (array): List of media files referenced in this stage
- `hiddenMessages` (array): Messages that can be revealed through interactions

---

## Puzzle Types

### 1. **textInput**
Players type text answers that are validated against patterns.

**Fields:**
- `question` (string): The question to display
- `correctAnswers` (array): Array of valid answers (regex or plain text)
- `partialAnswers` (array): Close answers with hints
- `caseSensitive` (boolean): Whether answer checking is case-sensitive
- `trimWhitespace` (boolean): Whether to trim spaces before checking

### 2. **urlNavigation**
Players must visit a specific URL path to proceed.

**Fields:**
- `question` (string): Instructions (e.g., "Visit /pista and find the keyword")
- `mediaReferences` (array): URLs the player must visit

### 3. **codeAnalysis**
Players analyze code or structured data to find answers.

**Fields:**
- `question` (string): The analysis question
- `correctAnswers` (array): Correct analysis answers
- `mediaReferences` (array): URLs containing code to analyze

**Example:**

### 4. **fileInteraction**
Players interact with uploaded or referenced files.

**Fields:**
- `question` (string): Instructions for file interaction
- `mediaReferences` (array): File paths to interact with

---

## Actions

Actions define what happens when puzzles are solved or stages load.

**Action Types:**

| Type | Parameters | Description |
|------|-----------|-------------|
| `showMessage` | `message` | Display a message to the player |
| `openUrl` | `url` | Open a URL in the game context |
| `loadStage` | `stageId` | Load and display a specific stage |
| `loadPuzzle` | `puzzleId` | Load a specific puzzle |
| `completeGame` | none | Mark the game as complete |

**Common Parameters:**
- `delayMs` (integer): Delay action execution by milliseconds

---

## Assets Organization

### `assets/docs/` Directory

This folder contains all static game assets referenced by `routeMappings`:

- **HTML Files** (`.html`): Web pages shown inline in the game
  - Example: `pista.html` (hints), `codigo.html` (code snippets)
- **Text Files** (`.txt`): Plain text documents
  - Example: `arquivo.txt` (file contents to analyze)
- **Images** (`.png`, `.jpg`, `.gif`): Embedded in HTML or displayed separately
- **Data Files** (`.json`, `.xml`, etc.): Game assets in various formats

**Best Practices:**
- Use clear, descriptive filenames
- Keep file sizes reasonable for web delivery
- Ensure HTML is self-contained (inline CSS/JS when possible)
- Use relative paths in HTML files carefully

---

## Game Flow

The game follows a linear or branching flow:

```
game.json
  ↓
startingStageId (stage_01)
  ├─ [Puzzle 1] → onCorrect → nextStageId (stage_02)
  ├─ [Puzzle 2] → onCorrect → Load Asset
  └─ [Puzzle 3] → onCorrect → completeGame
    ↓
stage_02
  ├─ [Puzzle 1]
  └─ [...]
    ↓
[More Stages...]
    ↓
completionMessage
```

---

## JSON Schema Validation

Both `game.json` and stage files must conform to JSON schemas:

- **Game Schema:** `schemas/game.schema.json`
- **Stage Schema:** `schemas/stage.schema.json`

These schemas enforce:
- Required fields are present
- Field types are correct
- Enum values are valid
- String patterns match requirements
- No unexpected additional properties

---

## Best Practices

### 1. **Naming Conventions**
- Stage IDs: `stage_01`, `stage_02` (lowercase, underscore-separated)
- Puzzle IDs: `puzzle_01`, `puzzle_02` (unique within a stage)
- URL slugs: `cold-chamber`, `dark-forest` (lowercase, hyphens only)
- Asset files: `pista.html`, `codigo.txt` (descriptive, lowercase)

### 2. **Puzzle Design**
- Keep questions clear and concise
- Provide multiple answer variations using regex when appropriate
- Use partial answers to guide players gently
- Set contextual hints to trigger at reasonable attempt/time thresholds
- Always include helpful feedback messages

### 3. **Asset Management**
- Keep assets organized by type (images, documents, code)
- Reference assets consistently in `mediaReferences`
- Declare all routes in `game.json`'s `routeMappings`
- Minimize asset file sizes for better performance

### 4. **Game Progression**
- Clearly define `nextStageId` to chain stages
- Use `onCorrect` and `onIncorrect` actions for feedback
- Add `onEnterActions` to set stage context
- Reserve `completeGame` action for the final stage

### 5. **Internationalization**
- Keep all text in JSON (easier to translate)
- Use consistent terminology across stages
- Consider left-to-right vs. right-to-left text in HTML assets

---

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Routes not loading | Check `routeMappings` in `game.json` and file paths in `assets/docs/` |
| Puzzles not validating | Ensure regex patterns are valid and answer values match expected types |
| Stage transitions fail | Verify `nextStageId` exists and matches another stage file's `stageId` |
| Hidden messages don't appear | Check that messages are properly formatted and stages/puzzles reference them |
| Schema validation errors | Run JSON through `schemas/game.schema.json` or `schemas/stage.schema.json` validator |

---

**Last Updated:** 2026-08-01