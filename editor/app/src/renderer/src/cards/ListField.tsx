// A repeatable field: a list of values, or a list of blocks of fields.
//
// The engine models several things as lists, from the groups an object can
// destroy to a damage rule per group. They are one widget rather than two
// because the only difference is whether an entry holds a value or an object.

import { Plus, X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { blankListEntry, renderScalarField } from './entries'
import type { FieldConfig, ListItemConfig, SelectOption } from './types'

interface ListFieldProps {
  config: FieldConfig
  item: ListItemConfig
  value: unknown[]
  optionsFor: (config: Pick<FieldConfig, 'options' | 'optionsFrom'>) => SelectOption[]
  // The whole list is committed at once: the engine replaces the field
  // wholesale, and a per entry update would have to rebuild it here anyway.
  onCommit: (entries: unknown[]) => void
}

function RemoveButton({
  onClick,
  label
}: {
  onClick: () => void
  label: string
}): React.JSX.Element {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon"
      className="size-6 shrink-0"
      aria-label={label}
      onClick={onClick}
    >
      <X className="size-3.5" aria-hidden />
    </Button>
  )
}

export function ListField({
  config,
  item,
  value,
  optionsFor,
  onCommit
}: ListFieldProps): React.JSX.Element {
  const entries = Array.isArray(value) ? value : []

  function replace(index: number, entry: unknown): void {
    onCommit(entries.map((existing, at) => (at === index ? entry : existing)))
  }

  function remove(index: number): void {
    onCommit(entries.filter((_, at) => at !== index))
  }

  function patchBlock(index: number, field: string, next: unknown): void {
    const entry = entries[index]
    const current = typeof entry === 'object' && entry !== null ? entry : {}
    replace(index, { ...current, [field]: next })
  }

  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-muted-foreground text-[10px] tracking-wide uppercase">
        {config.label}
      </span>

      {entries.length === 0 && (
        <p className="text-muted-foreground text-xs">Nothing configured yet.</p>
      )}

      {entries.map((entry, index) => {
        // Keyed by position: entries carry no id, and the value cannot serve as
        // one when two blank entries are the normal state right after adding.
        const key = index

        if (!item.fields) {
          return (
            <div key={key} className="flex items-center gap-1">
              <div className="min-w-0 flex-1">
                {renderScalarField(
                  // the item's own hints first, then the identity the widget
                  // needs; spreading last would put `input` back to undefined
                  {
                    ...item,
                    field: config.field,
                    label: item.label ?? '',
                    input: item.input ?? 'text'
                  },
                  entry,
                  optionsFor(item),
                  (next) => replace(index, next)
                )}
              </div>
              <RemoveButton onClick={() => remove(index)} label={`Remove ${config.label} entry`} />
            </div>
          )
        }

        const block =
          typeof entry === 'object' && entry !== null ? (entry as Record<string, unknown>) : {}

        return (
          <div key={key} className="border-border flex items-start gap-1 rounded-md border p-2">
            <div className="flex min-w-0 flex-1 flex-col gap-1.5">
              {item.fields.map((field) => (
                <div key={field.field}>
                  {renderScalarField(
                    field,
                    block[field.field],
                    optionsFor(field),
                    (next) => patchBlock(index, field.field, next),
                    true
                  )}
                </div>
              ))}
            </div>
            <RemoveButton onClick={() => remove(index)} label={`Remove ${config.label} entry`} />
          </div>
        )
      })}

      <Button
        type="button"
        variant="outline"
        size="sm"
        className="self-start"
        onClick={() => onCommit([...entries, blankListEntry(item)])}
      >
        <Plus aria-hidden />
        {config.addLabel ?? 'Add'}
      </Button>
    </div>
  )
}
