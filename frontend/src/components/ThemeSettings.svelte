<script lang="ts">
  import { get } from "svelte/store";
  import { t } from "../stores/i18n";
  import { pushToast } from "../stores/toast";
  import { formatToastWithError } from "../lib/formatWailsError";
  import * as PlatformService from "../../bindings/TcNo-Acc-Switcher/internal/platform/platformservice.js";
  import { appBgInfo, platformBgInfo, userOverriddenAppBg, setUserOverride } from "../stores/backgroundImage";
  import { currentThemeBgUrl } from "../lib/themes";
  import ThemePickerControls from "./ThemePickerControls.svelte";
  import BackgroundSettings from "./BackgroundSettings.svelte";
  import SettingsGroup from "./settings/SettingsGroup.svelte";
  import SettingsToggle from "./settings/SettingsToggle.svelte";
  import { animationsEnabled, setAnimationsEnabled } from "../stores/animationSettings";
  import { showSidebar, setShowSidebar } from "../stores/sidebarSettings";
  import { showSearchButton, setShowSearchButton } from "../stores/searchButtonSettings";
  import { showGameShortcuts, setShowGameShortcuts } from "../stores/shortcutsBarSettings";
  import InterfaceScaleSettings from "./InterfaceScaleSettings.svelte";

  $: showResetToThemeBg = !!$currentThemeBgUrl && ($appBgInfo.hasImage || $userOverriddenAppBg);

  let savingReduceMotion = false;

  /* Stored as "animations enabled", shown as "reduce motion": inverting at the
     switch costs less than migrating the stored setting. */
  async function toggleReduceMotion(): Promise<void> {
    if (savingReduceMotion) return;
    savingReduceMotion = true;
    const label = get(t)("Settings_ReduceMotion");
    const previous = get(animationsEnabled);
    /* Optimistic: the box renders from the store, so waiting for the round trip
       leaves it on the state the user just clicked away from. */
    animationsEnabled.set(!previous);
    try {
      await setAnimationsEnabled(!previous);
      pushToast({ type: "success", message: get(t)("Toast_SavedItem", { item: label }), duration: 4000 });
    } catch (e) {
      animationsEnabled.set(previous);
      pushToast({
        type: "error",
        message: formatToastWithError(get(t)("Toast_SaveFailed"), e),
        duration: 8000,
      });
    } finally {
      savingReduceMotion = false;
    }
  }

  function toggleShowSidebar(): void {
    const next = !get(showSidebar);
    setShowSidebar(next);
    pushToast({ type: "success", message: get(t)("Toast_SavedItem", { item: get(t)("Settings_ShowSidebar") }), duration: 3000 });
  }

  function toggleShowSearchButton(): void {
    const next = !get(showSearchButton);
    setShowSearchButton(next);
    pushToast({ type: "success", message: get(t)("Toast_SavedItem", { item: get(t)("Settings_ShowSearchButton") }), duration: 3000 });
  }

  function toggleShowGameShortcuts(): void {
    const next = !get(showGameShortcuts);
    setShowGameShortcuts(next);
    pushToast({ type: "success", message: get(t)("Toast_SavedItem", { item: get(t)("Settings_ShowGameShortcuts") }), duration: 3000 });
  }

  async function resetToThemeBg(): Promise<void> {
    try {
      if ($appBgInfo.hasImage) {
        await PlatformService.ClearAppBackground();
      }
      await setUserOverride(false);
      const info = await PlatformService.GetAppBackground();
      appBgInfo.set(info);
    } catch (e) {
      pushToast({
        type: "error",
        message: formatToastWithError(get(t)("Toast_SaveFailed"), e),
        duration: 8000,
      });
    }
  }
</script>

<SettingsGroup title={$t("Settings_Header_Theme")}>
  <div class="theme-controls">
    <ThemePickerControls />
  </div>

  <div class="settings-grid">
    <InterfaceScaleSettings />
    <SettingsToggle
      id="theme-reduce-motion"
      checked={!$animationsEnabled}
      disabled={savingReduceMotion}
      label={$t("Settings_ReduceMotion")}
      tooltip={$t("Settings_ReduceMotion_Tooltip")}
      span
      on:change={() => void toggleReduceMotion()}
    />
    <SettingsToggle
      id="theme-show-sidebar"
      checked={$showSidebar}
      label={$t("Settings_ShowSidebar")}
      tooltip={$t("Settings_ShowSidebar_Tooltip")}
      span
      on:change={toggleShowSidebar}
    />
    <SettingsToggle
      id="theme-show-search-button"
      checked={$showSearchButton}
      label={$t("Settings_ShowSearchButton")}
      tooltip={$t("Settings_ShowSearchButton_Tooltip")}
      span
      on:change={toggleShowSearchButton}
    />
    <SettingsToggle
      id="theme-show-game-shortcuts"
      checked={$showGameShortcuts}
      label={$t("Settings_ShowGameShortcuts")}
      tooltip={$t("Settings_ShowGameShortcuts_Tooltip")}
      span
      on:change={toggleShowGameShortcuts}
    />
  </div>

  {#if $appBgInfo.hasImage || showResetToThemeBg}
    <div class="bg-settings-row theme-bg-row">
      {#if showResetToThemeBg}
        <button type="button" class="btnicontext" on:click={() => void resetToThemeBg()}>
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" aria-hidden="true"><path d="M11.29 4.53A8.2 8.2 0 1 1 4.57 9.24L7.47 10.59A5 5 0 1 0 11.56 7.72ZM12.38 1.91 12.12 9.3 5.05 5.35Z"/></svg>
          {$t("Settings_ResetToThemeBackground")}
        </button>
      {/if}
      {#if $appBgInfo.hasImage}
        <BackgroundSettings target="app" />
      {/if}
    </div>
  {/if}

  {#if $platformBgInfo.hasImage}
    <div class="bg-settings-row theme-bg-row">
      <BackgroundSettings target="platform" />
    </div>
  {/if}
</SettingsGroup>

<style lang="scss">
  button {
    position: relative;
    height: 38px;
  }

  /* The same gutter every settings row carries, taken from the variable rather
     than repeated, so a theme that widens it moves these with the toggles. */
  .theme-controls,
  .theme-bg-row {
    padding-inline: var(--settings-toggle-pad-x, 0.4rem);
  }
</style>
