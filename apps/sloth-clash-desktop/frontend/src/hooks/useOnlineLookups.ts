import { createContext, use } from 'react'

/**
 * Whether the UI may contact third-party services (flag images, IP rows).
 * null = prefs not loaded yet: treated as "no", so nothing is requested before
 * the saved choice is known.
 */
export const OnlineLookupsContext = createContext<boolean | null>(null)

export const useOnlineLookups = () => use(OnlineLookupsContext)
