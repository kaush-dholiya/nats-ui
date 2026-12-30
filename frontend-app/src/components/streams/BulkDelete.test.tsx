// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { BulkDeleteBar } from './BulkDelete'

const confirmMock = vi.fn<(message?: string) => boolean>()

beforeEach(() => {
  confirmMock.mockReset().mockReturnValue(true)
  vi.stubGlobal('confirm', confirmMock)
})
afterEach(() => { cleanup(); vi.unstubAllGlobals() })

function setup(names: string[], onDelete = vi.fn().mockResolvedValue({ deleted: names.length, failed: [] })) {
  const onDone = vi.fn()
  const onClear = vi.fn()
  render(<BulkDeleteBar noun="stream" names={names} warning="Gone forever." onDelete={onDelete} onDone={onDone} onClear={onClear} />)
  return { onDelete, onDone, onClear, user: userEvent.setup() }
}

const deleteButton = () => screen.getByRole('button', { name: 'Delete selected' })

describe('BulkDeleteBar', () => {
  it('is hidden when nothing is selected', () => {
    setup([])
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('deletes after confirmation and reports the count', async () => {
    const { user, onDelete, onDone } = setup(['A', 'B'])
    await user.click(deleteButton())
    expect(confirmMock).toHaveBeenCalledWith('Delete 2 streams? Gone forever.\n\nA\nB')
    expect(onDelete).toHaveBeenCalledOnce()
    await waitFor(() => expect(onDone).toHaveBeenCalledWith(2))
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('does nothing when the confirmation is declined', async () => {
    confirmMock.mockReturnValue(false)
    const { user, onDelete, onDone } = setup(['A'])
    await user.click(deleteButton())
    expect(onDelete).not.toHaveBeenCalled()
    expect(onDone).not.toHaveBeenCalled()
  })

  it('names at most 10 items in the confirmation', async () => {
    const { user } = setup(Array.from({ length: 12 }, (_, i) => `S${i + 1}`))
    await user.click(deleteButton())
    const message = confirmMock.mock.calls[0][0]
    expect(message).toContain('S10\n…and 2 more')
    expect(message).not.toContain('S11')
  })

  it('shows partial failures until dismissed', async () => {
    const onDelete = vi.fn().mockResolvedValue({ deleted: 1, failed: [{ name: 'B', error: 'stream not found' }] })
    const { user, onDone } = setup(['A', 'B'], onDelete)
    await user.click(deleteButton())
    expect((await screen.findByRole('alert')).textContent).toContain('B: stream not found')
    expect(onDone).toHaveBeenCalledWith(1)
    await user.click(screen.getByRole('button', { name: 'Dismiss errors' }))
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('shows the error and still refreshes when the request fails', async () => {
    const { user, onDone } = setup(['A'], vi.fn().mockRejectedValue(new Error('not connected')))
    await user.click(deleteButton())
    expect((await screen.findByRole('alert')).textContent).toContain('not connected')
    expect(onDone).toHaveBeenCalledWith(0)
  })

  it('blocks a second delete while one is running', async () => {
    const { user, onDelete } = setup(['A'], vi.fn(() => new Promise(() => {})))
    await user.click(deleteButton())
    const busy = screen.getByRole<HTMLButtonElement>('button', { name: 'Deleting…' })
    expect(busy.disabled).toBe(true)
    await user.click(busy)
    expect(onDelete).toHaveBeenCalledOnce()
  })
})
