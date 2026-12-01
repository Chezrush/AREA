<script lang="ts">
  import { _ } from 'svelte-i18n'
  import { fetchAbout, logout } from './api'
  import fixture from '../xss-fixture.json'

  let { onlogout }: { onlogout: () => void } = $props()
  const about = fetchAbout()

  async function signOut() {
    await logout().catch(() => null)
    onlogout()
  }
</script>

<h1>{$_('services.title')}</h1>
<button type="button" onclick={signOut}>{$_('services.logout')}</button>

{#await about}
  <p role="status">{$_('services.loading')}</p>
{:then data}
  <p>{$_('services.version', { values: { version: data.version } })}</p>
  <ul>
    {#each data.services as s (s.name)}
      <li>
        <h2>{s.name}</h2>
        <p>{$_('services.auth', { values: { auth: s.auth } })}</p>
        <h3>{$_('services.actions')}</h3>
        {#if s.actions.length}
          <ul>{#each s.actions as a (a.name)}<li><code>{a.name}</code> : {a.description}</li>{/each}</ul>
        {:else}<p>{$_('services.none')}</p>{/if}
        <h3>{$_('services.reactions')}</h3>
        {#if s.reactions.length}
          <ul>{#each s.reactions as r (r.name)}<li><code>{r.name}</code> : {r.description}</li>{/each}</ul>
        {:else}<p>{$_('services.none')}</p>{/if}
      </li>
    {/each}
  </ul>
{:catch}
  <p class="error" role="alert">{$_('services.error')}</p>
{/await}

<section aria-labelledby="xss-title">
  <h2 id="xss-title">{$_('xss.title')}</h2>
  <p>{$_('xss.intro')}</p>
  <p id="xss-output" data-testid="xss">{fixture.payload}</p>
</section>
