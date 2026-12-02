package prompts

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type stringDefinitionConfig struct {
	id, label, description, placeholder, hint, help string
	defaultValue, fallbackValue                     Optional[string]
	headless                                        HeadlessBehavior
	accessibility                                   Accessibility
	pre                                             []Validator[string]
	transform                                       []Transformer[string]
	post                                            []Validator[string]
	retry                                           RetryPolicy
	cancel                                          CancelBehavior
	eof                                             EOFBehavior
	secret                                          SecretClass
}

// MultilineConfig defines a multiline text prompt.
type MultilineConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[string]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[string]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[string]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
	// Secret selects display/error redaction, not string-memory erasure.
	Secret SecretClass
}

// NewMultiline creates a multiline text prompt.
func NewMultiline(config MultilineConfig) (Prompt[string], error) {
	return newStringPrompt(
		KindMultiline,
		"define multiline prompt",
		stringDefinitionConfig{
			config.ID,
			config.Label,
			config.Description,
			config.Placeholder,
			config.Hint,
			config.Help,
			config.Default,
			config.Fallback,
			config.Headless,
			config.Accessibility,
			config.PreValidate,
			config.Transform,
			config.PostValidate,
			config.Retry,
			config.Cancel,
			config.EndOfInput,
			config.Secret,
		},
		func(input string) (string, error) {
			return input, nil
		},
	)
}

func parseSingleLine(input string) (string, error) {
	if strings.ContainsAny(input, "\r\n") {
		return "", parseIssue("text")
	}

	return input, nil
}

func newStringPrompt(
	kind PromptKind,
	operation string,
	config stringDefinitionConfig,
	parser func(string) (string, error),
) (Prompt[string], error) {
	if config.id == "" || config.label == "" {
		return Prompt[string]{}, invalidBehaviorDefinition(
			operation,
			config.id,
			fmt.Errorf("%w: identity and label are required", ErrInvalidDefinition),
		)
	}
	for _, callback := range config.pre {
		if callback == nil {
			return Prompt[string]{}, invalidBehaviorDefinition(
				operation,
				config.id,
				fmt.Errorf("%w: nil pre-validator", ErrInvalidDefinition),
			)
		}
	}
	for _, callback := range config.transform {
		if callback == nil {
			return Prompt[string]{}, invalidBehaviorDefinition(
				operation,
				config.id,
				fmt.Errorf("%w: nil transformer", ErrInvalidDefinition),
			)
		}
	}
	for _, callback := range config.post {
		if callback == nil {
			return Prompt[string]{}, invalidBehaviorDefinition(
				operation,
				config.id,
				fmt.Errorf("%w: nil post-validator", ErrInvalidDefinition),
			)
		}
	}
	retry, err := normalizeBehavior(config.retry, config.cancel, config.eof, config.secret)
	if err != nil {
		return Prompt[string]{}, invalidBehaviorDefinition(operation, config.id, err)
	}

	return Prompt[string]{
		definition: definition[string]{
			kind:          kind,
			id:            config.id,
			label:         config.label,
			description:   config.description,
			placeholder:   config.placeholder,
			hint:          config.hint,
			help:          config.help,
			defaultValue:  config.defaultValue,
			fallbackValue: config.fallbackValue,
			headless:      config.headless,
			accessibility: config.accessibility,
			preValidate:   append([]Validator[string](nil), config.pre...),
			transform:     append([]Transformer[string](nil), config.transform...),
			postValidate:  append([]Validator[string](nil), config.post...),
			retry:         retry,
			cancel:        config.cancel,
			endOfInput:    config.eof,
			secret:        config.secret,
			parse:         parser,
		},
	}, nil
}

// IntegerConfig defines a signed 64-bit integer prompt.
type IntegerConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[int64]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[int64]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[int64]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
}

// NewInteger creates a signed 64-bit integer prompt.
func NewInteger(config IntegerConfig) (Prompt[int64], error) {
	return newTypedPrompt(
		KindInteger,
		"define integer prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parseInteger,
	)
}

// DecimalConfig defines an exact base-10 prompt.
type DecimalConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[Decimal]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[Decimal]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[Decimal]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
}

// NewDecimal creates an exact base-10 decimal prompt.
func NewDecimal(config DecimalConfig) (Prompt[Decimal], error) {
	return newTypedPrompt(
		KindDecimal,
		"define decimal prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parseDecimal,
	)
}

// DurationConfig defines a Go duration prompt.
type DurationConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[time.Duration]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[time.Duration]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[time.Duration]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
}

// NewDuration creates a Go duration prompt.
func NewDuration(config DurationConfig) (Prompt[time.Duration], error) {
	parser := func(input string) (time.Duration, error) {
		value, err := time.ParseDuration(input)
		if err != nil {
			return 0, parseIssue("duration")
		}

		return value, nil
	}

	return newTypedPrompt(
		KindDuration,
		"define duration prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parser,
	)
}

// DateConfig defines an ISO calendar-date prompt.
type DateConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[Date]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[Date]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[Date]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
}

// NewDate creates an ISO calendar-date prompt.
func NewDate(config DateConfig) (Prompt[Date], error) {
	return newTypedPrompt(
		KindDate,
		"define date prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parseDate,
	)
}

// TimeConfig defines a wall-clock time prompt.
type TimeConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[TimeOfDay]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[TimeOfDay]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[TimeOfDay]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
}

// NewTime creates a wall-clock time prompt.
func NewTime(config TimeConfig) (Prompt[TimeOfDay], error) {
	return newTypedPrompt(
		KindTime,
		"define time prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parseTimeOfDay,
	)
}

// PathConfig defines a path prompt without filesystem access.
type PathConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[Path]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[Path]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[Path]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
	// Kind is filesystem intent only; parsing does not access the filesystem.
	Kind PathKind
}

// NewPath creates a path prompt that performs no filesystem access.
func NewPath(config PathConfig) (Prompt[Path], error) {
	if config.Kind > PathDirectory {
		return Prompt[Path]{}, invalidBehaviorDefinition(
			"define path prompt",
			config.ID,
			fmt.Errorf("%w: invalid path kind", ErrInvalidDefinition),
		)
	}
	parser := func(input string) (Path, error) {
		if input == "" || strings.ContainsRune(input, '\x00') {
			return Path{}, parseIssue("path")
		}

		return Path{value: input, kind: config.Kind}, nil
	}

	return newTypedPrompt(
		KindPath,
		"define path prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parser,
	)
}

// ConfirmConfig defines a localized yes/no prompt.
type ConfirmConfig struct {
	// ID, Label, Description, Placeholder, Hint, Help identify and describe the prompt;
	// ID/Label are required, other text is optional and sanitized at owned presentation
	// boundaries.
	ID, Label, Description, Placeholder, Hint, Help string
	// Default, Fallback distinguish present typed values from omission; execution
	// follows the selected behavior and caller authority.
	Default, Fallback Optional[bool]
	// Headless selects the noninteractive path; zero forbids headless execution.
	Headless HeadlessBehavior
	// Accessibility overrides localized label/description and adds textual navigation
	// guidance.
	Accessibility Accessibility
	// PreValidate, PostValidate are ordered callbacks before/after transformations;
	// slices are copied, callback state and context cooperation are not owned.
	PreValidate, PostValidate []Validator[bool]
	// Transform contains ordered synchronous transformations; context cooperation and
	// retained values remain caller-owned.
	Transform []Transformer[bool]
	// Retry bounds invalid interactive submissions; zero selects three attempts.
	Retry RetryPolicy
	// Cancel selects explicit cancel resolution; zero returns ErrCanceled.
	Cancel CancelBehavior
	// EndOfInput selects EOF/Ctrl-D resolution; zero returns ErrEndOfInput.
	EndOfInput EOFBehavior
	// Accept, Reject are copied true/false spellings; empty slices use defaults, values
	// trim/lowercase and must not overlap.
	Accept, Reject []string
}

// NewConfirm creates a localized yes/no prompt.
func NewConfirm(config ConfirmConfig) (Prompt[bool], error) {
	accept := append([]string(nil), config.Accept...)
	reject := append([]string(nil), config.Reject...)
	// The case form avoids a pathological condition-negation mutation timeout.
	switch len(accept) { //nolint:gocritic // the case form avoids a pathological condition-negation mutation timeout
	case 0:
		accept = []string{"y", "yes", "true", "1"}
	}
	// The case form avoids a pathological condition-negation mutation timeout.
	switch len(reject) { //nolint:gocritic // the case form avoids a pathological condition-negation mutation timeout
	case 0:
		reject = []string{"n", "no", "false", "0"}
	}
	values := make(map[string]bool)
	for _, value := range accept {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if _, duplicate := values[normalized]; normalized == "" || duplicate {
			return Prompt[bool]{}, invalidBehaviorDefinition(
				"define confirm prompt",
				config.ID,
				fmt.Errorf(
					"%w: invalid or duplicate confirmation value",
					ErrInvalidDefinition,
				),
			)
		}
		values[normalized] = true
	}
	for _, value := range reject {
		normalized := strings.ToLower(strings.TrimSpace(value))
		if _, duplicate := values[normalized]; normalized == "" || duplicate {
			return Prompt[bool]{}, invalidBehaviorDefinition(
				"define confirm prompt",
				config.ID,
				fmt.Errorf(
					"%w: overlapping confirmation values",
					ErrInvalidDefinition,
				),
			)
		}
		values[normalized] = false
	}
	parser := func(input string) (bool, error) {
		value, ok := values[strings.ToLower(strings.TrimSpace(input))]
		if !ok {
			return false, parseIssue("confirmation")
		}

		return value, nil
	}

	return newTypedPrompt(
		KindConfirm,
		"define confirm prompt",
		config.ID,
		config.Label,
		config.Description,
		config.Placeholder,
		config.Hint,
		config.Help,
		config.Default,
		config.Fallback,
		config.Headless,
		config.Accessibility,
		config.PreValidate,
		config.Transform,
		config.PostValidate,
		config.Retry,
		config.Cancel,
		config.EndOfInput,
		SecretNone,
		parser,
	)
}

func newTypedPrompt[T any](
	kind PromptKind,
	operation, id, label, description, placeholder, hint, help string,
	defaultValue, fallbackValue Optional[T],
	headless HeadlessBehavior,
	accessibility Accessibility,
	pre []Validator[T],
	transform []Transformer[T],
	post []Validator[T],
	retry RetryPolicy,
	cancel CancelBehavior,
	eof EOFBehavior,
	secret SecretClass,
	parser func(string) (T, error),
) (Prompt[T], error) {
	if id == "" || label == "" {
		return Prompt[T]{}, invalidBehaviorDefinition(
			operation,
			id,
			fmt.Errorf("%w: identity and label are required", ErrInvalidDefinition),
		)
	}
	for _, callback := range pre {
		if callback == nil {
			return Prompt[T]{}, invalidBehaviorDefinition(
				operation,
				id,
				fmt.Errorf("%w: nil pre-validator", ErrInvalidDefinition),
			)
		}
	}
	for _, callback := range transform {
		if callback == nil {
			return Prompt[T]{}, invalidBehaviorDefinition(
				operation,
				id,
				fmt.Errorf("%w: nil transformer", ErrInvalidDefinition),
			)
		}
	}
	for _, callback := range post {
		if callback == nil {
			return Prompt[T]{}, invalidBehaviorDefinition(
				operation,
				id,
				fmt.Errorf("%w: nil post-validator", ErrInvalidDefinition),
			)
		}
	}
	normalizedRetry, err := normalizeBehavior(retry, cancel, eof, secret)
	if err != nil {
		return Prompt[T]{}, invalidBehaviorDefinition(operation, id, err)
	}

	return Prompt[T]{
		definition: definition[T]{
			kind:          kind,
			id:            id,
			label:         label,
			description:   description,
			placeholder:   placeholder,
			hint:          hint,
			help:          help,
			defaultValue:  defaultValue,
			fallbackValue: fallbackValue,
			headless:      headless,
			accessibility: accessibility,
			preValidate:   append([]Validator[T](nil), pre...),
			transform:     append([]Transformer[T](nil), transform...),
			postValidate:  append([]Validator[T](nil), post...),
			retry:         normalizedRetry,
			cancel:        cancel,
			endOfInput:    eof,
			secret:        secret,
			parse:         parser,
		},
	}, nil
}

// Parse converts explicit caller-supplied input and applies the prompt's typed
// validation pipeline without acquiring terminal input.
func Parse[T any](
	ctx context.Context,
	prompt Prompt[T],
	input string,
	dependencies any,
) (T, error) {
	var zero T
	if ctx == nil {
		return zero, invalidBehaviorDefinition(
			"parse prompt",
			prompt.ID(),
			ErrInvalidDefinition,
		)
	}
	if err := ctx.Err(); err != nil {
		return zero, contextFailure(prompt.ID(), err)
	}
	if prompt.definition.parse == nil {
		return zero, promptFailure(prompt.ID(), ErrUnsupported)
	}
	value, err := prompt.definition.parse(input)
	if err != nil {
		return zero, validationFailure(prompt.ID(), err, prompt.definition.secret)
	}

	return applyPipeline(ctx, prompt.definition, value, dependencies, false)
}
