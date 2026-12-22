<script lang="ts">
  import { _, locale } from 'svelte-i18n'
  import { LOCALES } from './lib/i18n'
  import ServerUrl from './lib/ServerUrl.svelte'
  import Login from './lib/Login.svelte'
  import Services from './lib/Services.svelte'

  let user = $state<string | null>(null)
</script>

<a class="skip" href="#main">{$_('app.skip')}</a>
<header>
  <p><strong>{$_('app.title')}</strong></p>
  <div>
    <label for="lang">{$_('lang.label')}</label>
    <select id="lang" bind:value={$locale}>
      {#each LOCALES as l (l)}
        <option value={l}>{$_(`lang.${l}`)}</option>
      {/each}
    </select>
  </div>
</header>
<main id="main">
  {#if user}
    <Services onlogout={() => (user = null)} />
  {:else}
    <h1>{$_('login.title')}</h1>
    <ServerUrl />
    <Login onlogin={(u) => (user = u)} />
  {/if}
</main>
