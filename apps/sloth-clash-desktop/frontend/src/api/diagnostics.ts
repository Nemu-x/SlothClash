/** Runtime diagnostics: event ring, privileged-service log tail, Advanced
 *  page tools (path inspector, geo status, restart-core / reset-cache /
 *  update geo data). */
export {
  CopyTunDiagnostics,
  GetAdvancedGeoStatus,
  GetAdvancedPaths,
  GetRuntimeDiagEvents,
  OpenPathInExplorer,
  ReadServiceLatestLog,
  ResetSubscriptionCache,
  RestartCore,
  UpdateGeoData,
} from '../../wailsjs/go/main/App'
