import { useQuery, useQueryClient } from '@tanstack/react-query'
import { useCallback } from 'react'

import {
  ClearFailedConnections,
  FetchFailedConnections,
} from '../../api/connections'
import type { main } from '../../api/models'

const KEY = ['failed-connections']

/** Connections whose outbound could not be reached (kept by the core, newest first). */
export function useFailedConnections(enabled: boolean) {
  const qc = useQueryClient()
  const { data } = useQuery({
    queryKey: KEY,
    queryFn: () =>
      FetchFailedConnections() as Promise<main.FailedConnectionsOverview>,
    enabled,
    refetchInterval: enabled ? 3500 : false,
  })
  const clear = useCallback(async () => {
    await ClearFailedConnections()
    await qc.invalidateQueries({ queryKey: KEY })
  }, [qc])
  return { failed: data ?? null, clear }
}
