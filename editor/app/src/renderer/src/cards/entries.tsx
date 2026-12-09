// Turning one configured value into a widget, and deciding what a value starts
// as. Kept apart from the widgets themselves so the file exports no components,
// which is what lets fast refresh keep working for them.

import { CheckboxField, NumberField, SelectField, SliderField, TextField } from './fields'
import type { FieldConfig, InputType, ListItemConfig, ScalarInput, SelectOption } from './types'

/**
 * Dispatches a single value to the widget its config asks for.
 *
 * Lives here rather than in the generator so a list entry and a card field go
 * through exactly the same code, which is what keeps an entry's inputs looking
 * like the rest of the panel.
 */
export function renderScalarField(
  config: FieldConfig,
  value: unknown,
  options: SelectOption[],
  onCommit: (value: unknown) => void,
  stacked = false
): React.JSX.Element {
  switch (config.input as ScalarInput) {
    case 'checkbox':
      return (
        <CheckboxField
          config={config}
          value={value === true}
          onCommit={onCommit}
          stacked={stacked}
        />
      )
    case 'select':
      return (
        <SelectField
          config={config}
          value={typeof value === 'string' ? value : ''}
          options={options}
          onCommit={onCommit}
          stacked={stacked}
        />
      )
    case 'slider':
      return (
        <SliderField
          config={config}
          value={Number(value ?? 0)}
          onCommit={onCommit}
          stacked={stacked}
        />
      )
    case 'text':
      return (
        <TextField
          config={config}
          value={typeof value === 'string' ? value : ''}
          onCommit={onCommit}
          stacked={stacked}
        />
      )
    case 'number':
      return (
        <NumberField
          config={config}
          value={Number(value ?? 0)}
          onCommit={onCommit}
          stacked={stacked}
        />
      )
  }
}

/** What an entry's field starts as, so a newly added entry is already valid. */
export function defaultValueFor(config: {
  input?: InputType
  default?: FieldConfig['default']
  min?: number
}): unknown {
  if (config.default !== undefined) return config.default
  switch (config.input) {
    case 'checkbox':
      return false
    case 'number':
    case 'slider':
      // the lower bound rather than zero, so a field the engine requires to be
      // positive does not start at a value it would reject
      return config.min ?? 0
    case 'list':
      return []
    default:
      return ''
  }
}

/** A blank entry for a list, built from whatever its item describes. */
export function blankListEntry(item: ListItemConfig): unknown {
  if (!item.fields) return defaultValueFor({ input: item.input, min: item.min })

  const entry: Record<string, unknown> = {}
  for (const field of item.fields) entry[field.field] = defaultValueFor(field)
  return entry
}
