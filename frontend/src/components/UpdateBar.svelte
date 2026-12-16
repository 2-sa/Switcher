<script lang="ts">
  import * as AppEvents from "../../bindings/events/index.js";
  import { onMount } from "svelte";
  import { fly } from "svelte/transition";
  import { cubicOut } from "svelte/easing";
  import { motionEnabled } from "../lib/animation";
  import { Events } from "@wailsio/runtime";
  import { t } from "../stores/i18n";
  import { installUpdateNow } from "../lib/checkForUpdates";
  import { pushToast } from "../stores/toast";
  import "../styles/UpdateBar.scss";

  type UpdatePhase = "idle" | "available" | "starting" | "downloading" | "verifying" | "installing";

  let phase: UpdatePhase = "idle";
  let dismissed = false;
  let versionLabel = "";
  let writtenBytes = 0;
  let totalBytes = 0;
  let rateBytesPerSec = 0;

  $: busy = phase === "starting" || phase === "downloading" || phase === "verifying" || phase === "installing";
  $: visible = phase !== "idle" && (busy || !dismissed);
  $: percent = totalBytes > 0 ? Math.min(100, Math.round((writtenBytes / totalBytes) * 100)) : 0;

  function formatMB(bytes: number): string {
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  }

  $: statusText = (() => {
    if (phase === "starting") {
      return $t("Updater_Downloading");
    }
    if (phase === "downloading") {
      if (totalBytes > 0) {
        const rate = rateBytesPerSec > 0 ? ` • ${formatMB(rateBytesPerSec)}/s` : "";
        return `${$t("Updater_Downloading")} ${percent}% (${formatMB(writtenBytes)} / ${formatMB(totalBytes)}${rate})`;
      }
      return $t("Updater_Downloading");
    }
    if (phase === "verifying") {
      return $t("Updater_Verifying");
    }
    if (phase === "installing") {
      return $t("Updater_Installing");
    }
    return versionLabel ? `${$t("Update")} (${versionLabel})` : $t("Update");
  })();

  onMount(() => {
    const unsubs = [
      Events.On(AppEvents.AppUpdateAvailable, () => {
        if (!busy) {
          phase = "available";
          dismissed = false;
        }
      }),
      Events.On("wails:updater:download-started", (ev) => {
        const rel = ev.data as { version?: string } | null;
        if (rel?.version) {
          versionLabel = rel.version.startsWith("v") ? rel.version : `v${rel.version}`;
        }
        writtenBytes = 0;
        totalBytes = 0;
        rateBytesPerSec = 0;
        phase = "downloading";
        dismissed = false;
      }),
      Events.On("wails:updater:download-progress", (ev) => {
        const p = ev.data as { written?: number; total?: number; rate?: number } | null;
        if (!p) return;
        writtenBytes = typeof p.written === "number" ? p.written : writtenBytes;
        totalBytes = typeof p.total === "number" ? p.total : totalBytes;
        rateBytesPerSec = typeof p.rate === "number" ? p.rate : rateBytesPerSec;
        phase = "downloading";
        dismissed = false;
      }),
      Events.On("wails:updater:verifying", () => {
        phase = "verifying";
        dismissed = false;
      }),
      Events.On("wails:updater:installing", () => {
        phase = "installing";
        dismissed = false;
      }),
      Events.On("wails:updater:update-ready", () => {
        phase = "installing";
        dismissed = false;
      }),
      Events.On("wails:updater:error", (ev) => {
        const info = ev.data as { message?: string } | null;
        phase = "available";
        if (info?.message) {
          pushToast({
            type: "error",
            message: `${$t("Toast_FailedUpdateCheck")}: ${info.message}`,
            duration: 8000,
          });
        }
      }),
    ];
    return () => {
      for (const off of unsubs) off?.();
    };
  });

  function closeBar(): void {
    if (busy) return;
    dismissed = true;
  }

  function startOneClickUpdate(): void {
    if (busy) return;
    phase = "starting";
    dismissed = false;
    void installUpdateNow().finally(() => {
      if (phase === "starting") {
        phase = "available";
      }
    });
  }

  function onBarClick(e: MouseEvent): void {
    const el = e.target as HTMLElement | null;
    if (!el || el.closest(".updateBar__close")) {
      return;
    }
    startOneClickUpdate();
  }

  function onBarKeydown(e: KeyboardEvent): void {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      startOneClickUpdate();
    }
  }
</script>

{#if visible}
  {#if busy}
    <div
      class="updateBar updateBar--busy"
      role="status"
      aria-live="polite"
      transition:fly={{ y: -12, duration: motionEnabled() ? 220 : 0, easing: cubicOut }}
    >
      {#if phase === "downloading" && totalBytes > 0}
        <div class="updateBar__progress" style:width="{percent}%" aria-hidden="true"></div>
      {:else}
        <div class="updateBar__progress updateBar__progress--indeterminate" aria-hidden="true"></div>
      {/if}
      <span class="updateBar__label">{statusText}</span>
    </div>
  {:else}
    <div
      class="updateBar"
      role="button"
      tabindex="0"
      transition:fly={{ y: -12, duration: motionEnabled() ? 220 : 0, easing: cubicOut }}
      on:click={onBarClick}
      on:keydown={onBarKeydown}
    >
      <span class="updateBar__label">{statusText}</span>
      <button
        type="button"
        class="updateBar__close"
        id="closeUpdateBar"
        aria-label={$t("Button_Close")}
        on:click|stopPropagation={closeBar}
      >
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" aria-hidden="true">
          <path
            d="M256 8C119 8 8 119 8 256s111 248 248 248 248-111 248-248S393 8 256 8zm121.6 313.1c4.7 4.7 4.7 12.3 0 17L338 377.6c-4.7 4.7-12.3 4.7-17 0L256 312l-65.1 65.6c-4.7 4.7-12.3 4.7-17 0L134.4 338c-4.7-4.7-4.7-12.3 0-17l65.6-65-65.6-65.1c-4.7-4.7-4.7-12.3 0-17l39.6-39.6c4.7-4.7 12.3-4.7 17 0l65 65.7 65.1-65.6c4.7-4.7 12.3-4.7 17 0l39.6 39.6c4.7 4.7 4.7 12.3 0 17L312 256l65.6 65.1z"
          />
        </svg>
      </button>
    </div>
  {/if}
{/if}
