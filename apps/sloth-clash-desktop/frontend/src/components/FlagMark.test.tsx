import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { OnlineLookupsContext } from '../hooks/useOnlineLookups'

import { FlagMark } from './FlagMark'

const flag = (lookups: boolean | null) =>
  render(
    <OnlineLookupsContext value={lookups}>
      <FlagMark iso2="de" width={20} height={14} />
    </OnlineLookupsContext>,
  ).container

describe('FlagMark', () => {
  it('loads the flag image only when online lookups are on', () => {
    expect(flag(true).querySelector('img')?.src).toBe(
      'https://flagcdn.com/w20/de.png',
    )
  })

  it.each([false, null])('makes no request when lookups are %s', (v) => {
    const c = flag(v)
    expect(c.querySelector('img')).toBeNull()
    expect(c.textContent).not.toBe('')
  })
})
