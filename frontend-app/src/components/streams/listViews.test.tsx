// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { api } from '../../lib/api'
import { useStore } from '../../stores/appStore'
import type { ServerInfo, StreamInfo } from '../../types'
import { ConsumersView } from './ConsumersView'
import { StreamsView } from './StreamsView'

const consumer = (streamName: string, name: string) => ({
  name, streamName, pendingMessages: 0, ackPending: 0, waitingPulls: 0, totalDelivered: 0,
  deliverPolicy: 'DeliverAll', ackPolicy: 'AckExplicit', filterSubject: '', isPull: true, deliverSubject: '',
})
const stream = (name: string) => ({
  name, subjects: [`${name}.>`], storage: 'File', retention: 'Limits', replicas: 1,
  messages: 0, bytes: 0, consumers: 0, numSubjects: 0,
}) as unknown as StreamInfo

const consumerPage = (consumers: ReturnType<typeof consumer>[], total = consumers.length, offset = 0) =>
  ({ consumers, total, offset, limit: 100 })
const streamPage = (names: string[], total = names.length, offset = 0) =>
  ({ streams: names.map(stream), total, offset, limit: 50 })

beforeEach(() => {
  vi.stubGlobal('confirm', () => true)
  vi.spyOn(api, 'getStreams').mockResolvedValue([])
  useStore.setState({ session: { connectionId: 'c1', serverInfo: {} as ServerInfo, status: 'connected' } })
})
afterEach(() => { cleanup(); vi.restoreAllMocks(); vi.unstubAllGlobals() })

const clickButton = (name: string | RegExp) => userEvent.click(screen.getByRole('button', { name }))
const clickBox = (name: string) => userEvent.click(screen.getByRole('checkbox', { name }))

describe('ConsumersView', () => {
  const all = [consumer('A', 'w1'), consumer('A', 'w2'), consumer('B', 'w3')]

  it('bulk deletes only the selected consumers, then reloads', async () => {
    const list = vi.spyOn(api, 'getConsumersPaginated').mockResolvedValue(consumerPage(all))
    const del = vi.spyOn(api, 'deleteConsumers').mockResolvedValue({ deleted: 2, failed: [] })
    render(<ConsumersView />)
    await screen.findByText('w1')

    await clickBox('Select consumer w1')
    await clickBox('Select consumer w3')
    screen.getByText('2 consumers selected')
    list.mockResolvedValue(consumerPage([all[1]]))
    await clickButton('Delete selected')

    expect(del).toHaveBeenCalledWith('c1', [{ streamName: 'A', name: 'w1' }, { streamName: 'B', name: 'w3' }])
    await waitFor(() => expect(screen.queryByText('w1')).toBeNull())
    expect(screen.queryByText(/selected$/)).toBeNull()
  })

  it('selects and clears the whole page from the header', async () => {
    vi.spyOn(api, 'getConsumersPaginated').mockResolvedValue(consumerPage(all))
    render(<ConsumersView />)
    await screen.findByText('w1')
    await clickBox('Select all consumers on this page')
    screen.getByText('3 consumers selected')
    await clickBox('Select all consumers on this page')
    expect(screen.queryByText(/selected$/)).toBeNull()
  })

  it('clears the selection when searching', async () => {
    vi.spyOn(api, 'getConsumersPaginated').mockResolvedValue(consumerPage(all))
    render(<ConsumersView />)
    await screen.findByText('w1')
    await clickBox('Select consumer w1')
    fireEvent.change(screen.getByPlaceholderText(/^Search name/), { target: { value: 'A' } })
    expect(screen.queryByText(/selected$/)).toBeNull()
  })

  it('ignores a slow response to an older search', async () => {
    // Every request stays pending until the test answers it.
    const answer = new Map<string, (page: ReturnType<typeof consumerPage>) => void>()
    vi.spyOn(api, 'getConsumersPaginated').mockImplementation((_id, _offset, _limit, search = '') =>
      new Promise(resolve => { answer.set(search, resolve) }))
    render(<ConsumersView />)
    fireEvent.change(screen.getByPlaceholderText(/^Search name/), { target: { value: 'B' } })
    await waitFor(() => expect(answer.has('B')).toBe(true))

    await act(async () => answer.get('B')!(consumerPage([all[2]])))
    screen.getByText('w3')
    await act(async () => answer.get('')!(consumerPage(all)))
    screen.getByText('w3')
    expect(screen.queryByText('w1')).toBeNull()
  })
})

describe('StreamsView', () => {
  it('goes back a page after deleting everything on the last page', async () => {
    const list = vi.spyOn(api, 'getStreamsPaginated').mockImplementation(async (_id, offset) =>
      offset === 0 ? streamPage(['S1'], 52) : streamPage(['S51', 'S52'], 52, offset))
    const del = vi.spyOn(api, 'deleteStreams').mockResolvedValue({ deleted: 2, failed: [] })
    render(<StreamsView />)
    await screen.findByText('S1')
    await clickButton(/^Next/)
    await screen.findByText('S51')
    await clickBox('Select all streams on this page')
    await clickButton('Delete selected')

    expect(del).toHaveBeenCalledWith('c1', ['S51', 'S52'])
    await screen.findByText('S1')
    expect(list).toHaveBeenLastCalledWith('c1', 0, 50, '')
  })

  it('stays on the page and shows the reason when a delete fails', async () => {
    const list = vi.spyOn(api, 'getStreamsPaginated').mockImplementation(async (_id, offset) =>
      offset === 0 ? streamPage(['S1'], 52) : streamPage(['S51', 'S52'], 52, offset))
    vi.spyOn(api, 'deleteStreams').mockResolvedValue({ deleted: 1, failed: [{ name: 'S52', error: 'timeout' }] })
    render(<StreamsView />)
    await screen.findByText('S1')
    await clickButton(/^Next/)
    await screen.findByText('S51')
    await clickBox('Select all streams on this page')
    await clickButton('Delete selected')

    expect((await screen.findByRole('alert')).textContent).toContain('S52: timeout')
    expect(list).toHaveBeenLastCalledWith('c1', 50, 50, '')
  })
})
