// The shape of config/component-cards.yaml, as the generator understands it.

export const INPUT_TYPES = ['number', 'text', 'checkbox', 'select', 'slider', 'list'] as const
export type InputType = (typeof INPUT_TYPES)[number]

// Everything a list entry can be. A list of lists has no sensible UI, and
// nothing in the engine asks for one.
export type ScalarInput = Exclude<InputType, 'list'>

// Option lists the config cannot know statically. `inputKeys` is the engine's
// own key mapping, fetched from the backend; `groups` is the set of groups the
// current scene actually uses. Neither is ever restated in the config.
export const OPTION_SOURCES = ['inputKeys', 'groups'] as const
export type OptionSource = (typeof OPTION_SOURCES)[number]

export interface SelectOption {
  value: string
  label: string
}

// One comparison, deliberately not an expression language: it can be checked
// when the config loads and cannot loop.
export interface Condition {
  field: string
  equals: string | number | boolean
}

// What one entry of a list holds: either a single value, or a block of named
// fields. Exactly one of `input` and `fields` is set.
export interface ListItemConfig {
  label?: string
  // single-value entries, such as a list of group names
  input?: ScalarInput
  options?: SelectOption[]
  optionsFrom?: OptionSource
  min?: number
  max?: number
  step?: number
  // block entries, such as a damage rule per group
  fields?: FieldConfig[]
}

export interface FieldConfig {
  field: string
  label: string
  input: InputType
  help?: string
  // What a freshly added list entry starts as. Components validate their data,
  // so an entry has to be acceptable the moment it is added: OnCollisionDamage
  // rejects a damage of zero, and an entry nobody can save is not an entry.
  default?: string | number | boolean
  // list
  item?: ListItemConfig
  addLabel?: string
  // number and slider
  min?: number
  max?: number
  step?: number
  // select
  options?: SelectOption[]
  optionsFrom?: OptionSource
  visibleIf?: Condition
  // Values committed alongside this field when a checkbox is switched on.
  // Some components validate a flag and its dependent fields together, so
  // enabling the flag alone would be rejected.
  enables?: Record<string, string | number | boolean>
}

export interface RowConfig {
  fields: FieldConfig[]
  visibleIf?: Condition
}

export interface ComponentCardConfig {
  description?: string
  rows: RowConfig[]
}

export interface CardConfig {
  version: number
  components: Record<string, ComponentCardConfig>
}

// The version this build of the generator understands. A config declaring
// anything else is rejected rather than guessed at.
export const SUPPORTED_VERSION = 1

// A row holds at most this many fields: the Attributes panel is too narrow to
// stay legible past it.
export const MAX_FIELDS_PER_ROW = 4
