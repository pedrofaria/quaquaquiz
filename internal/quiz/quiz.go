// Package quiz parses, validates and writes the `.qqq.yaml` quiz file.
//
// The file is edited by hand by a teacher, so error messages are user facing
// (pt-BR, per AGENTS.md rule 13) and always carry the path of the offending
// field, e.g. `questions[2].correct`. Unknown keys are warnings, never errors
// (V-07): a quiz written for a newer version must keep loading.
package quiz

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Bounds of the schema (specs/18 §2).
const (
	MaxNameChars    = 120
	MaxPromptChars  = 300
	MaxChoiceChars  = 120
	MinChoices      = 2
	MaxChoices      = 6
	DefaultQuestion = 30 * time.Second
)

// Config mirrors the `config:` block. Optional in the file: missing keys take
// the defaults from specs/21 V-06.
type Config struct {
	RandomizeQuestions bool
	RandomizeChoices   bool
	ShowLeaderboard    bool
	AllowLateJoin      bool
	SpeedScoring       bool
	QuestionTime       time.Duration
	LockOnFirstTap     bool
	// LeaderboardTime: how long the partial leaderboard stays before the next
	// question opens by itself. 0 means manual (ADR-0105).
	LeaderboardTime time.Duration
}

// DefaultConfig returns the values used when the file omits them (V-06).
func DefaultConfig() Config {
	return Config{
		RandomizeQuestions: false,
		RandomizeChoices:   true,
		ShowLeaderboard:    true,
		AllowLateJoin:      false,
		SpeedScoring:       true,
		QuestionTime:       DefaultQuestion,
		LockOnFirstTap:     false,
	}
}

// Question is one item of the quiz. `Correct` is the 0-based index into
// Choices (specs/18 S-01): the answer is positional, not textual.
type Question struct {
	Prompt  string
	Correct int
	Choices []string
}

// Quiz is a loaded quiz file.
type Quiz struct {
	// File is the base name on disk (`capitais.qqq.yaml`). Not part of the YAML.
	File string
	Name string
	// Config holds the effective values (file values merged over defaults).
	Config Config
	// Questions keep the file order.
	Questions []Question
	// Warnings are non fatal problems (unknown keys, ignored content).
	Warnings []string

	// durationErr keeps the raw questionTime when it does not parse, so
	// Validate can report the field path instead of silently using a default.
	durationErr string
	// leaderboardDurErr is the same idea for config.leaderboardTime (V-14).
	leaderboardDurErr string
}

// ValidationError points at one field that must be fixed.
type ValidationError struct {
	Path    string
	Message string
}

func (e ValidationError) Error() string { return e.Path + ": " + e.Message }

// Errors is the collection returned by Parse/Validate, sorted by path.
type Errors []ValidationError

func (e Errors) Error() string {
	parts := make([]string, len(e))
	for i, err := range e {
		parts[i] = err.Error()
	}
	return strings.Join(parts, "; ")
}

// ErrEmptyFile is returned when the file has no content at all.
var ErrEmptyFile = errors.New("arquivo vazio")

// rawConfig uses pointers so we can tell "absent" from "false".
type rawConfig struct {
	RandomizeQuestions *bool   `yaml:"randomizeQuestions"`
	RandomizeChoices   *bool   `yaml:"randomizeChoices"`
	ShowLeaderboard    *bool   `yaml:"showLeaderboard"`
	AllowLateJoin      *bool   `yaml:"allowLateJoin"`
	SpeedScoring       *bool   `yaml:"speedScoring"`
	QuestionTime       *string `yaml:"questionTime"`
	LockOnFirstTap     *bool   `yaml:"lockOnFirstTap"`
	LeaderboardTime    *string `yaml:"leaderboardTime"`
}

type rawQuestion struct {
	Prompt  string   `yaml:"prompt"`
	Correct *int     `yaml:"correct"`
	Choices []string `yaml:"choices"`
}

type rawQuiz struct {
	Name      string        `yaml:"name"`
	Config    *rawConfig    `yaml:"config"`
	Questions []rawQuestion `yaml:"questions"`
}

// Parse turns file bytes into a Quiz plus the list of fatal validation errors.
// Warnings (unknown keys) come back inside the Quiz, which is still usable.
func Parse(data []byte) (*Quiz, Errors) {
	q := &Quiz{Config: DefaultConfig()}

	var raw rawQuiz
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return q, Errors{{Path: "arquivo", Message: fmt.Sprintf("YAML inválido: %v", err)}}
	}
	if raw.Name == "" && raw.Config == nil && len(raw.Questions) == 0 {
		return q, Errors{{Path: "arquivo", Message: ErrEmptyFile.Error()}}
	}

	q.Name = strings.TrimSpace(raw.Name)
	q.Warnings = unknownFieldWarnings(data)
	if raw.Config != nil {
		applyConfig(q, raw.Config)
	}

	for _, rq := range raw.Questions {
		correct := 0
		if rq.Correct != nil {
			correct = *rq.Correct
		}
		q.Questions = append(q.Questions, Question{
			Prompt:  rq.Prompt,
			Correct: correct,
			Choices: append([]string(nil), rq.Choices...),
		})
	}

	if errs := q.Validate(); len(errs) > 0 {
		return q, errs
	}
	return q, nil
}

// ParseFile reads and parses a quiz file; File is set from the path.
func ParseFile(path string) (*Quiz, Errors) {
	data, err := os.ReadFile(path)
	if err != nil {
		return &Quiz{Config: DefaultConfig()}, Errors{{Path: "arquivo", Message: err.Error()}}
	}
	q, errs := Parse(data)
	q.File = baseName(path)
	return q, errs
}

func applyConfig(q *Quiz, src *rawConfig) {
	dst := &q.Config
	setBool := func(d *bool, target *bool) {
		if d != nil {
			*target = *d
		}
	}
	setBool(src.RandomizeQuestions, &dst.RandomizeQuestions)
	setBool(src.RandomizeChoices, &dst.RandomizeChoices)
	setBool(src.ShowLeaderboard, &dst.ShowLeaderboard)
	setBool(src.AllowLateJoin, &dst.AllowLateJoin)
	setBool(src.SpeedScoring, &dst.SpeedScoring)
	setBool(src.LockOnFirstTap, &dst.LockOnFirstTap)

	if src.QuestionTime != nil {
		raw := strings.TrimSpace(*src.QuestionTime)
		d, err := time.ParseDuration(raw)
		if err != nil {
			// Do not fall back silently: the file says something the app cannot
			// understand, so Validate must fail with the field path (V-06).
			q.durationErr = fmt.Sprintf("duração inválida: %q (use 30s, 1m, 45s…)", raw)
			dst.QuestionTime = 0
			return
		}
		dst.QuestionTime = d
	}

	if src.LeaderboardTime != nil {
		raw := strings.TrimSpace(*src.LeaderboardTime)
		d, err := time.ParseDuration(raw)
		if err != nil {
			q.leaderboardDurErr = fmt.Sprintf("duração inválida: %q (use 0s, 8s, 1m…)", raw)
			dst.LeaderboardTime = 0
			return
		}
		dst.LeaderboardTime = d
	}
}

// Validate checks the invariants of specs/18 §4 (V-01…V-06 plus the size bounds).
func (q *Quiz) Validate() Errors {
	var errs Errors

	if q.Name == "" {
		errs = append(errs, ValidationError{Path: "name", Message: "obrigatório"})
	} else if len([]rune(q.Name)) > MaxNameChars {
		errs = append(errs, ValidationError{
			Path:    "name",
			Message: fmt.Sprintf("máximo de %d caracteres", MaxNameChars),
		})
	}

	switch {
	case q.durationErr != "":
		errs = append(errs, ValidationError{Path: "config.questionTime", Message: q.durationErr})
	case q.Config.QuestionTime <= 0:
		errs = append(errs, ValidationError{
			Path:    "config.questionTime",
			Message: "precisa ser maior que zero (ex.: 30s)",
		})
	case q.Config.QuestionTime%time.Second != 0:
		errs = append(errs, ValidationError{
			Path:    "config.questionTime",
			Message: "use múltiplos de 1s",
		})
	}

	switch {
	case q.leaderboardDurErr != "":
		errs = append(errs, ValidationError{Path: "config.leaderboardTime", Message: q.leaderboardDurErr})
	case q.Config.LeaderboardTime < 0:
		errs = append(errs, ValidationError{Path: "config.leaderboardTime", Message: "precisa ser zero ou positivo"})
	case q.Config.LeaderboardTime%time.Second != 0:
		errs = append(errs, ValidationError{Path: "config.leaderboardTime", Message: "use múltiplos de 1s"})
	}

	if len(q.Questions) == 0 {
		errs = append(errs, ValidationError{Path: "questions", Message: "precisa de ao menos 1 pergunta"})
		return errs
	}

	for i, question := range q.Questions {
		at := "questions[" + strconv.Itoa(i) + "]"
		prompt := strings.TrimSpace(question.Prompt)
		if prompt == "" {
			errs = append(errs, ValidationError{Path: at + ".prompt", Message: "obrigatório"})
		} else if len([]rune(prompt)) > MaxPromptChars {
			errs = append(errs, ValidationError{
				Path:    at + ".prompt",
				Message: fmt.Sprintf("máximo de %d caracteres", MaxPromptChars),
			})
		}

		if n := len(question.Choices); n < MinChoices || n > MaxChoices {
			errs = append(errs, ValidationError{
				Path: at + ".choices",
				Message: fmt.Sprintf("precisa de %d a %d alternativas (tem %d)",
					MinChoices, MaxChoices, n),
			})
		}
		for j, choice := range question.Choices {
			if strings.TrimSpace(choice) == "" {
				errs = append(errs, ValidationError{
					Path:    at + ".choices[" + strconv.Itoa(j) + "]",
					Message: "alternativa vazia",
				})
			} else if len([]rune(choice)) > MaxChoiceChars {
				errs = append(errs, ValidationError{
					Path:    at + ".choices[" + strconv.Itoa(j) + "]",
					Message: fmt.Sprintf("máximo de %d caracteres", MaxChoiceChars),
				})
			}
		}

		if question.Correct < 0 || question.Correct >= len(question.Choices) {
			localized := fmt.Sprintf("fora do intervalo (0..%d)", len(question.Choices)-1)
			if len(question.Choices) == 0 {
				localized = "não existe: a pergunta não tem alternativas"
			}
			errs = append(errs, ValidationError{Path: at + ".correct", Message: localized})
		}
	}

	sort.SliceStable(errs, func(i, j int) bool { return errs[i].Path < errs[j].Path })
	return errs
}

// Publishable reports whether the quiz can be enabled for players.
func (q *Quiz) Publishable() bool { return len(q.Validate()) == 0 }

// Write renders the quiz back to YAML with a stable field order. Every config
// value is written explicitly so the file reads as documentation of itself.
func (q *Quiz) Write() ([]byte, error) {
	type outQuestion struct {
		Prompt  string   `yaml:"prompt"`
		Correct int      `yaml:"correct"`
		Choices []string `yaml:"choices"`
	}
	type outConfig struct {
		RandomizeQuestions bool   `yaml:"randomizeQuestions"`
		RandomizeChoices   bool   `yaml:"randomizeChoices"`
		ShowLeaderboard    bool   `yaml:"showLeaderboard"`
		AllowLateJoin      bool   `yaml:"allowLateJoin"`
		SpeedScoring       bool   `yaml:"speedScoring"`
		QuestionTime       string `yaml:"questionTime"`
		LockOnFirstTap     bool   `yaml:"lockOnFirstTap"`
		LeaderboardTime    string `yaml:"leaderboardTime,omitempty"`
	}
	type outQuiz struct {
		Name      string        `yaml:"name"`
		Config    outConfig     `yaml:"config"`
		Questions []outQuestion `yaml:"questions"`
	}

	out := outQuiz{
		Name: q.Name,
		Config: outConfig{
			RandomizeQuestions: q.Config.RandomizeQuestions,
			RandomizeChoices:   q.Config.RandomizeChoices,
			ShowLeaderboard:    q.Config.ShowLeaderboard,
			AllowLateJoin:      q.Config.AllowLateJoin,
			SpeedScoring:       q.Config.SpeedScoring,
			QuestionTime:       q.Config.QuestionTime.String(),
			LockOnFirstTap:     q.Config.LockOnFirstTap,
		},
	}
	if q.Config.LeaderboardTime > 0 {
		out.Config.LeaderboardTime = q.Config.LeaderboardTime.String()
	}
	for _, question := range q.Questions {
		out.Questions = append(out.Questions, outQuestion{
			Prompt:  question.Prompt,
			Correct: question.Correct,
			Choices: append([]string(nil), question.Choices...),
		})
	}

	var buf bytes.Buffer
	if err := render(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// render encodes the document as YAML into w. It lives apart from Write so the
// error branch can be exercised with a failing writer in tests.
func render(w io.Writer, out any) error {
	enc := yaml.NewEncoder(w)
	enc.SetIndent(2)
	if err := enc.Encode(out); err != nil {
		return err
	}
	return enc.Close()
}

// unknownFieldWarnings lists keys this version does not understand. The file
// still loads (V-07); the panel shows the warnings next to the quiz.
func unknownFieldWarnings(data []byte) []string {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil
	}

	var warnings []string
	top := map[string]bool{"name": true, "config": true, "questions": true}
	warnings = append(warnings, checkKeys(root, "", top)...)

	for i := 0; i < len(root.Content); i += 2 {
		key, value := root.Content[i].Value, root.Content[i+1]

		switch key {
		case "config":
			if value.Kind == yaml.MappingNode {
				allowed := map[string]bool{
					"randomizeQuestions": true, "randomizeChoices": true,
					"showLeaderboard": true, "allowLateJoin": true,
					"speedScoring": true, "questionTime": true, "lockOnFirstTap": true,
					"leaderboardTime": true,
				}
				warnings = append(warnings, checkKeys(value, "config.", allowed)...)
			}
		case "questions":
			if value.Kind != yaml.SequenceNode {
				continue
			}
			allowed := map[string]bool{"prompt": true, "correct": true, "choices": true}
			for idx, item := range value.Content {
				if item.Kind != yaml.MappingNode {
					continue
				}
				warnings = append(warnings, checkKeys(item, "questions["+strconv.Itoa(idx)+"].", allowed)...)
			}
		}
	}
	return warnings
}

func checkKeys(node *yaml.Node, prefix string, allowed map[string]bool) []string {
	var warnings []string
	for i := 0; i < len(node.Content); i += 2 {
		key := node.Content[i].Value
		if !allowed[key] {
			warnings = append(warnings, "campo desconhecido: "+prefix+key+" (ignorado)")
		}
	}
	return warnings
}

func baseName(path string) string {
	if idx := strings.LastIndexAny(path, "/\\"); idx >= 0 {
		return path[idx+1:]
	}
	return path
}
