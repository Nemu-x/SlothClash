/**
 * Desktop preferences: close-to-tray, launch-on-startup, start-minimized,
 * tray availability, preferred UI language, window-visibility hook.
 */
export {
  GetDesktopPrefs,
  GetLaunchOnStartupPreference,
  GetPreferredLanguage,
  GetTrayAvailability,
  OnWindowBecameVisible,
  SetAppAutoUpdateEnabled,
  SetCloseToTrayPreference,
  SetExperimentalSettings,
  SetHwidEnabled,
  SetLaunchOnStartupPreference,
  SetOnlineLookupsEnabled,
  SetTraySettings,
  SetUISettings,
  SetUiLanguage,
  StartedMinimized,
} from '../../wailsjs/go/main/App'
