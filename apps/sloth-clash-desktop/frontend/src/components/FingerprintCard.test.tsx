import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { main } from '../api/models'
import { renderWithProviders } from '../test/render'
import { wailsApp } from '../test/wailsMock'

import { FingerprintCard } from './FingerprintCard'

describe('FingerprintCard', () => {
  it('defaults to modern and shows what the core really sends', async () => {
    wailsApp.stub('GetFingerprintStatus', () => ({
      supported: true,
      running: true,
      policy: 'modern',
      names: [
        { name: 'chrome', client: 'Chrome', version: '155', mlkem: true },
        { name: 'edge', client: 'Edge', version: '85', mlkem: false },
      ],
    }))
    const onCommit = vi.fn()
    renderWithProviders(
      <FingerprintCard
        prefs={new main.FingerprintSettings({})}
        onCommit={onCommit}
      />,
    )
    expect(screen.getByRole('combobox')).toHaveValue('modern')
    expect(await screen.findByText('Chrome 155 · ML-KEM')).toBeVisible()
    expect(screen.queryByText('Edge 85')).toBeNull()
    fireEvent.change(screen.getByRole('combobox'), {
      target: { value: 'compatibility' },
    })
    expect(onCommit).toHaveBeenCalledWith('compatibility')
  })

  it('says so when the core has no policy', async () => {
    wailsApp.stub('GetFingerprintStatus', () => ({
      supported: false,
      running: false,
      names: [],
    }))
    renderWithProviders(
      <FingerprintCard
        prefs={new main.FingerprintSettings({ policy: 'compatibility' })}
        onCommit={vi.fn()}
      />,
    )
    expect(screen.getByRole('combobox')).toHaveValue('compatibility')
    expect(
      await screen.findByText(
        'The bundled core does not support this setting.',
      ),
    ).toBeVisible()
  })
})
