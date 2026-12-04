<script lang="ts">
  import { onMount } from "svelte";
  import * as PlatformService from "../../../bindings/github.com/equalignorecase/Smurfy/internal/platform/platformservice.js";
  import { openExternalUrl } from "../../lib/openExternalUrl";
  import { t } from "../../stores/i18n";
  import { checkForUpdatesManually } from "../../lib/checkForUpdates";

  const GITHUB_REPO_URL = "https://github.com/equalignorecase/Smurfy";
  const OPEN_SOURCE_LICENSES_URL = `${GITHUB_REPO_URL}/blob/main/OPEN_SOURCE_LICENSES.txt`;
  const DISCLAIMER_URL = `${GITHUB_REPO_URL}/blob/main/DISCLAIMER.md`;
  const DISCORD_URL = "https://discord.gg/cheterin";

  const WHATS_NEW_KEYS = [
    "Modal_WhatsNew_Item1",
    "Modal_WhatsNew_Item2",
    "Modal_WhatsNew_Item3",
    "Modal_WhatsNew_Item4",
    "Modal_WhatsNew_Item5",
    "Modal_WhatsNew_Item6",
    "Modal_WhatsNew_Item7",
    "Modal_WhatsNew_Item8",
  ] as const;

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
  <div class="brandBlock">
    <img class="brand-mark__logo" src="/img/smurfy-logo.png" alt="" width="72" height="72" draggable="false" />
  </div>
  <div class="rightContent">
    <h2>Smurfy</h2>
    <p>{$t("Modal_Info_Creator")}</p>
    <div class="linksList">
      <a href={GITHUB_REPO_URL} on:click={(e) => openExternal(GITHUB_REPO_URL, e)}>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="modalIcoGitHub">
          <use href="img/icons/ico_github.svg#icoGitHub"></use>
        </svg>
        {$t("Modal_Info_ViewGitHub")}
      </a>
      <a href={DISCORD_URL} on:click={(e) => openExternal(DISCORD_URL, e)}>
        {$t("Feedback_DiscordLink")}
      </a>
      <a href={DISCLAIMER_URL} on:click={(e) => openExternal(DISCLAIMER_URL, e)}>
        <svg viewBox="0 0 2084 2084" aria-hidden="true" class="modalIcoDoc">
          <use href="img/icons/ico_doc.svg#icoDoc"></use>
        </svg>
        {$t("Modal_Info_Disclaimer")}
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

<section class="whats-new" aria-labelledby="whats-new-title">
  <h3 id="whats-new-title" class="whats-new__title">{$t("Modal_WhatsNew_Title")}</h3>
  <p class="whats-new__intro">{$t("Modal_WhatsNew_Intro")}</p>
  <ul class="whats-new__list">
    {#each WHATS_NEW_KEYS as key}
      <li>{$t(key)}</li>
    {/each}
  </ul>
</section>

<div class="versionIdentifier">
  <span>{$t("Modal_Info_Version")}: <button type="button" class="version-link" on:click={() => void onVersionClick()}>{currentVersion}</button></span>
</div>

<style lang="scss">
  .about-modal {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 1rem;
    align-items: flex-start;
  }

  .brandBlock {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100px;
    height: 100px;
    border-radius: var(--radius-lg, 12px);
    background: var(--code);
    border: 1px solid rgba(var(--accentInt), 0.25);
  }

  .brand-mark__logo {
    width: 72px;
    height: 72px;
    display: block;
    object-fit: contain;
    border-radius: 10px;
  }

  .rightContent {
    flex: 1 1 200px;
    min-width: 0;
  }

  .rightContent h2 {
    margin: 0 0 0.5rem;
    font-size: 1.35rem;
    font-weight: 700;
    letter-spacing: 0.02em;
  }

  .rightContent p {
    margin: 0 0 0.75rem;
    color: var(--text-subtle-gray);
  }

  .linksList {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }

  .linksList svg {
    flex-shrink: 0;
    margin-right: 0.25rem;
    width: 1.5rem;
    height: 1.5rem;

    use {
      fill: var(--whiteSecondary);
    }
  }

  .whats-new {
    margin-top: 1rem;
    padding: 0.85rem 1rem;
    border-radius: var(--radius-lg, 12px);
    border: 1px solid rgba(var(--accentInt), 0.28);
    background: linear-gradient(
      165deg,
      rgba(var(--accentInt), 0.12) 0%,
      rgba(0, 0, 0, 0.18) 100%
    );
  }

  .whats-new__title {
    margin: 0 0 0.35rem;
    font-size: 1.05rem;
    font-weight: 700;
    letter-spacing: 0.02em;
    color: var(--accent, #ff4655);
  }

  .whats-new__intro {
    margin: 0 0 0.55rem;
    font-size: 0.88rem;
    color: var(--text-subtle-gray, #a7abbe);
  }

  .whats-new__list {
    margin: 0;
    padding-left: 1.15rem;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    font-size: 0.88rem;
    line-height: 1.35;
    color: var(--whiteSecondary, #fff);
  }

  .whats-new__list li::marker {
    color: var(--accent, #ff4655);
  }

  .versionIdentifier {
    margin-top: 0.75rem;
    padding-top: 0.5rem;
    border-top: 1px solid var(--border-bar-bg);
    font-size: 0.85rem;
    opacity: 0.85;
  }

  .version-link {
    background: none;
    border: none;
    padding: 0;
    font: inherit;
    color: var(--accent, #FF4655);
    text-decoration: underline;
    cursor: pointer;

    &:hover {
      opacity: 0.85;
    }
  }
</style>
