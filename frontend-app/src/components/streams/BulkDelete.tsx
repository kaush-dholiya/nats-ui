import { useState } from 'react'
import { AlertCircle, Trash2, X } from 'lucide-react'
import { toast } from '../layout/Toast'
import type { BulkDeleteResult } from '../../types'

const MAX_NAMES_IN_CONFIRM = 10

/** Selection toolbar for bulk deletes. Failures stay visible until dismissed. */
export function BulkDeleteBar({ noun, names, warning, onDelete, onDone, onClear }: {
  noun: string
  names: string[]
  warning: string
  onDelete: () => Promise<BulkDeleteResult>
  /** Called after every attempt, with the number of items known to be deleted. */
  onDone: (deleted: number) => void
  onClear: () => void
}) {
  const [deleting, setDeleting] = useState(false)
  const [errors, setErrors] = useState<string[]>([])

  const plural = (n: number) => `${n} ${noun}${n !== 1 ? 's' : ''}`

  const handleDelete = async () => {
    const shown = names.slice(0, MAX_NAMES_IN_CONFIRM).join('\n')
    const more = names.length > MAX_NAMES_IN_CONFIRM ? `\n…and ${names.length - MAX_NAMES_IN_CONFIRM} more` : ''
    if (!confirm(`Delete ${plural(names.length)}? ${warning}\n\n${shown}${more}`)) return

    setDeleting(true)
    setErrors([])
    let deleted = 0
    try {
      const result = await onDelete()
      deleted = result.deleted
      if (deleted > 0) toast('success', `Deleted ${plural(deleted)}`)
      setErrors(result.failed.map(f => `${f.name}: ${f.error}`))
    } catch (e) {
      setErrors([e instanceof Error ? e.message : 'Bulk delete failed'])
    } finally {
      setDeleting(false)
      onDone(deleted)
    }
  }

  return (
    <>
      {(names.length > 0 || deleting) && (
        <div style={{
          margin: '12px 28px', padding: '8px 14px', borderRadius: '8px', flexShrink: 0,
          background: 'var(--bg-elevated)', border: '1px solid var(--border)',
          display: 'flex', alignItems: 'center', gap: '10px', fontSize: '12px',
        }}>
          <span style={{ flex: 1, color: 'var(--text-primary)' }}>{plural(names.length)} selected</span>
          <button onClick={onClear} disabled={deleting} style={{
            background: 'none', border: '1px solid var(--border)', borderRadius: '6px', padding: '5px 10px',
            cursor: deleting ? 'not-allowed' : 'pointer', color: 'var(--text-secondary)', fontSize: '12px',
          }}>Clear</button>
          <button onClick={handleDelete} disabled={deleting} style={{
            background: 'rgba(239,68,68,0.15)', border: '1px solid rgba(239,68,68,0.3)', borderRadius: '6px',
            padding: '5px 10px', cursor: deleting ? 'not-allowed' : 'pointer', color: 'var(--red)', fontSize: '12px',
            display: 'flex', alignItems: 'center', gap: '5px', opacity: deleting ? 0.6 : 1,
          }}>
            <Trash2 size={12} /> {deleting ? 'Deleting…' : 'Delete selected'}
          </button>
        </div>
      )}
      {errors.length > 0 && (
        <div role="alert" style={{
          margin: '12px 28px', padding: '10px 14px', borderRadius: '8px', flexShrink: 0,
          background: 'rgba(239,68,68,0.08)', border: '1px solid rgba(239,68,68,0.2)',
          display: 'flex', alignItems: 'flex-start', gap: '8px', fontSize: '12px', color: 'var(--red)',
        }}>
          <AlertCircle size={13} style={{ flexShrink: 0, marginTop: '2px' }} />
          <div style={{ flex: 1, maxHeight: '120px', overflow: 'auto' }}>
            <div>Some {noun}s could not be deleted:</div>
            {errors.map(err => <div key={err} style={{ fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{err}</div>)}
          </div>
          <button onClick={() => setErrors([])} aria-label="Dismiss errors" style={{
            background: 'none', border: 'none', cursor: 'pointer', color: 'var(--red)', display: 'flex', padding: '2px',
          }}><X size={13} /></button>
        </div>
      )}
    </>
  )
}

export function SelectCheckbox({ checked, indeterminate = false, onChange, label }: {
  checked: boolean; indeterminate?: boolean; onChange: () => void; label: string
}) {
  return (
    <input
      type="checkbox"
      checked={checked}
      ref={el => { if (el) el.indeterminate = indeterminate }}
      onChange={onChange}
      aria-label={label}
      style={{ cursor: 'pointer', accentColor: 'var(--accent)', display: 'block', margin: 0 }}
    />
  )
}
