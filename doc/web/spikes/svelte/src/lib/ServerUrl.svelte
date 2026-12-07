<script lang="ts">
  import { _ } from 'svelte-i18n'
  import { getApiUrl, setApiUrl } from './api'

  let url = $state(getApiUrl())
  let status = $state<'idle' | 'saved' | 'invalid'>('idle')

  function save(e: SubmitEvent) {
    e.preventDefault()
    try {
      const u = new URL(url)
      if (u.protocol !== 'http:' && u.protocol !== 'https:') throw new Error()
      setApiUrl(u.origin)
      url = u.origin
      status = 'saved'
    } catch {
      status = 'invalid'
    }
  }
</script>

<form onsubmit={save} novalidate>
  <fieldset>
    <legend>{$_('server.legend')}</legend>
    <label for="api-url">{$_('server.label')}</label>
    <input
      id="api-url"
      type="url"
      bind:value={url}
      aria-invalid={status === 'invalid'}
      aria-describedby={status === 'invalid' ? 'api-url-hint api-url-error' : 'api-url-hint'}
    />
    <p id="api-url-hint" class="hint">{$_('server.hint')}</p>
    {#if status === 'invalid'}
      <p id="api-url-error" class="error">{$_('server.invalid')}</p>
    {/if}
    <button type="submit">{$_('server.save')}</button>
    <p role="status">{status === 'saved' ? $_('server.saved') : ''}</p>
  </fieldset>
</form>
