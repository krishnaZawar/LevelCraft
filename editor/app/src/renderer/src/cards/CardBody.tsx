// The generator: turns a component's config rows into its card body.
//
// This is the only place that decides how a field is edited, which is what
// keeps every card consistent no matter who adds the next component.

import { useMemo } from 'react'
import { sceneGroupsFrom, useEditorStore } from '@/store/editorStore'
import { resolveRows } from './config'
import { CheckboxField } from './fields'
import { renderScalarField } from './entries'
import { ListField } from './ListField'
import type { Condition, FieldConfig, InputType, SelectOption } from './types'

// The narrowest each widget stays usable at, in rem. A row pairs its fields
// while they all clear their own minimum and stacks them once they do not, so
// a pair of number boxes still sits side by side in a panel too narrow for a
// pair of sliders.
const MIN_FIELD_WIDTH: Record<InputType, number> = {
  number: 5,
  text: 5,
  select: 6,
  // a label, a track worth dragging, and the value it is showing
  slider: 7.5,
  // the label is a sentence rather than a letter
  checkbox: 7,
  // entries stack vertically and blocks are bordered, so a list always takes
  // a row of its own
  list: 100
}

interface CardBodyProps {
  componentName: string
  details: Record<string, unknown>
  // Takes a patch rather than one field, because switching a flag on can need
  // its dependent fields set in the same update to pass engine validation.
  onCommit: (patch: Record<string, unknown>) => void
}

// Anything carrying option hints: a field, or one entry of a list.
type OptionsResolver = (config: Pick<FieldConfig, 'options' | 'optionsFrom'>) => SelectOption[]

function isVisible(condition: Condition | undefined, details: Record<string, unknown>): boolean {
  if (!condition) return true
  return details[condition.field] === condition.equals
}

function renderField(
  config: FieldConfig,
  details: Record<string, unknown>,
  optionsFor: OptionsResolver,
  onCommit: CardBodyProps['onCommit']
): React.JSX.Element | null {
  const value = details[config.field]
  // Text-like inputs are remounted whenever the stored value changes, so they
  // always start from what the component holds rather than a stale draft. The
  // slider syncs itself instead, because remounting it would drop focus
  // mid-adjustment.
  // JSON rather than String(): a value can be any shape, and String() on an
  // object yields "[object Object]" for every one of them.
  const key = config.input === 'slider' ? config.field : `${config.field}:${JSON.stringify(value)}`
  const commit = (next: unknown): void => onCommit({ [config.field]: next })

  switch (config.input) {
    // Only a checkbox can bring other fields with it, so it is the one case
    // the generator handles itself rather than delegating.
    case 'checkbox':
      return (
        <CheckboxField
          key={key}
          config={config}
          value={value === true}
          onCommit={(checked) =>
            onCommit(
              checked && config.enables
                ? { [config.field]: true, ...config.enables }
                : { [config.field]: checked }
            )
          }
        />
      )
    case 'list':
      // The validator guarantees an item, so this is unreachable; returning
      // nothing beats asserting a cast that could one day be wrong.
      if (!config.item) return null
      return (
        <ListField
          key={config.field}
          config={config}
          item={config.item}
          value={Array.isArray(value) ? value : []}
          optionsFor={optionsFor}
          onCommit={commit}
        />
      )
    default:
      return <span key={key}>{renderScalarField(config, value, optionsFor(config), commit)}</span>
  }
}

export function CardBody({
  componentName,
  details,
  onCommit
}: CardBodyProps): React.JSX.Element | null {
  const inputKeys = useEditorStore((state) => state.inputKeys)
  const gameObjects = useEditorStore((state) => state.gameObjects)
  // Memoised against the objects themselves: deriving this inside the selector
  // hands the store a new array every render, which it reads as a change.
  const sceneGroups = useMemo(() => sceneGroupsFrom(gameObjects), [gameObjects])

  const { rows } = resolveRows(componentName, details)
  if (rows.length === 0) return null

  // Dynamic lists come from the engine rather than the config, so the key
  // mapping is stated once in the backend and never copied into YAML.
  const optionsFor: OptionsResolver = (config) => {
    if (config.optionsFrom === 'inputKeys') return inputKeys
    if (config.optionsFrom === 'groups') return sceneGroups
    return config.options ?? []
  }

  return (
    <div className="space-y-2 px-2.5 pt-0.5 pb-2.5">
      {rows.map((row, rowIndex) => {
        if (!isVisible(row.visibleIf, details)) return null

        const fields = row.fields.filter((field) => isVisible(field.visibleIf, details))
        if (fields.length === 0) return null

        const minWidth = Math.max(...fields.map((field) => MIN_FIELD_WIDTH[field.input]))

        return (
          <div
            key={rowIndex}
            className="grid gap-x-3 gap-y-1.5"
            // Fields sit side by side while they fit and stack once they do
            // not, rather than being squeezed into a fixed number of columns
            // until their controls have no width left. The min() keeps the
            // track from exceeding a panel narrower than the minimum itself,
            // which would push the card past its own edge.
            style={{
              gridTemplateColumns: `repeat(auto-fit, minmax(min(100%, ${minWidth}rem), 1fr))`
            }}
          >
            {fields.map((field) => renderField(field, details, optionsFor, onCommit))}
          </div>
        )
      })}
    </div>
  )
}
