<script lang="ts">
  import { _ } from 'svelte-i18n'
  import { ApiError, login } from './api'

  let { onlogin }: { onlogin: (user: string) => void } = $props()

  let username = $state('')
  let password = $state('')
  let errors = $state<{ username?: string; password?: string; form?: string }>({})
  let pending = $state(false)

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    errors = {}
    if (!username) errors.username = $_('login.required', { values: { field: $_('login.username').toLowerCase() } })
    if (!password) errors.password = $_('login.required', { values: { field: $_('login.password').toLowerCase() } })
    if (errors.username || errors.password) return
    pending = true
    try {
      const res = await login(username, password)
      onlogin(res.username)
    } catch (err) {
      // L'erreur d'identifiants est liée au champ mot de passe (et à l'identifiant) via aria-describedby.
      errors = err instanceof ApiError && err.status === 401 ? { form: $_('login.invalid') } : { form: $_('login.network') }
    } finally {
      pending = false
    }
  }
</script>

<form onsubmit={submit} novalidate>
  <label for="username">{$_('login.username')}</label>
  <input
    id="username"
    name="username"
    autocomplete="username"
    bind:value={username}
    aria-invalid={!!(errors.username || errors.form)}
    aria-describedby={errors.username ? 'username-error' : errors.form ? 'form-error' : undefined}
  />
  {#if errors.username}<p id="username-error" class="error">{errors.username}</p>{/if}

  <label for="password">{$_('login.password')}</label>
  <input
    id="password"
    name="password"
    type="password"
    autocomplete="current-password"
    bind:value={password}
    aria-invalid={!!(errors.password || errors.form)}
    aria-describedby={errors.password ? 'password-error' : errors.form ? 'form-error' : undefined}
  />
  {#if errors.password}<p id="password-error" class="error">{errors.password}</p>{/if}

  {#if errors.form}<p id="form-error" class="error" role="alert">{errors.form}</p>{/if}
  <button type="submit" disabled={pending}>{pending ? $_('login.pending') : $_('login.submit')}</button>
</form>
