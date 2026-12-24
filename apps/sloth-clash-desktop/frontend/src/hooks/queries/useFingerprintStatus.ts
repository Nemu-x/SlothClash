import { useQuery } from '@tanstack/react-query'

import { GetFingerprintStatus } from '../../api/core'
import type { main } from '../../api/models'

/** What the running core sends for the generic fingerprint names. */
export function useFingerprintStatus(policy: string) {
  const { data } = useQuery({
    queryKey: ['fingerprint-status', policy],
    queryFn: () => GetFingerprintStatus() as Promise<main.FingerprintStatus>,
    refetchInterval: 5000,
  })
  return data ?? null
}
