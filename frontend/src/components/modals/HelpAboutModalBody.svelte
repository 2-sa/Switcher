<script lang="ts">
  import { onMount } from "svelte";
  import * as PlatformService from "../../../bindings/TcNo-Acc-Switcher/internal/platform/platformservice.js";
  import { openExternalUrl } from "../../lib/openExternalUrl";
  import { t } from "../../stores/i18n";
  import { checkForUpdatesManually } from "../../lib/checkForUpdates";

  const REPO_URL = "https://github.com/2-sa/Switcher";
  const OPEN_SOURCE_LICENSES_URL = "https://github.com/2-sa/Switcher/blob/master/OPEN_SOURCE_LICENSES.txt";

  let currentVersion = "0.0.0";

  onMount(() => {
    void PlatformService.GetAppVersion()
      .then((v) => {
        currentVersion = v || "0.0.0";
      })
      .catch(() => {
        currentVersion = "0.0.0";
      });
  });

  function openExternal(url: string, e: MouseEvent): void {
    e.preventDefault();
    void openExternalUrl(url);
  }

  async function onVersionClick(): Promise<void> {
    await checkForUpdatesManually();
  }
</script>

<div class="about-modal">
  <div class="imgDiv">
    <img width="84" height="84" src="/img/BearSwitcher-Logo.png" draggable="false" alt="BearSwitcher" />
  </div>
  <div class="rightContent">
    <h2>BearSwitcher</h2>
    <div class="linksList">
      <a href={REPO_URL} on:click={(e) => openExternal(REPO_URL, e)}>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="modalIcoGitHub">
          <use href="img/icons/ico_github.svg#icoGitHub"></use>
        </svg>
        {$t("Modal_Info_ViewGitHub")}
      </a>
      <a href={OPEN_SOURCE_LICENSES_URL} on:click={(e) => openExternal(OPEN_SOURCE_LICENSES_URL, e)}>
        <svg viewBox="0 0 2084 2084" aria-hidden="true" class="modalIcoDoc">
          <use href="img/icons/ico_doc.svg#icoDoc"></use>
        </svg>
        Open source licenses
      </a>
    </div>
  </div>
</div>
<div class="versionIdentifier">
  <span>{$t("Modal_Info_Version")}: <button type="button" class="fancyLink version-link" on:click={() => void onVersionClick()}>{currentVersion}</button></span>
</div>

<style lang="scss">
  .about-modal {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: center;
  }

  .imgDiv {
    flex: 0 0 auto;
  }

  .imgDiv img {
    display: block;
    border-radius: 16px;
    object-fit: contain;
  }

  .rightContent {
    flex: 1 1 200px;
    min-width: 0;
  }

  .rightContent h2 {
    margin: 0 0 0.65rem;
    font-size: 1.25rem;
  }

  .linksList {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }

  .linksList svg {
    flex-shrink: 0;
    margin-inline-end: 0.35rem;
    width: 1.25rem;
    height: 1.25rem;

    use {
      fill: var(--whiteSecondary);
    }
  }

  .versionIdentifier {
    margin-top: 0.85rem;
    padding-top: 0.6rem;
    border-top: 1px solid var(--shell-line, var(--border-bar-bg));
    font-size: 13px;
    color: var(--shell-muted, var(--whiteSecondary));
  }

  .version-link {
    text-decoration: underline;
    font-variant-numeric: tabular-nums;
  }
</style>
