<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { login, HttpError } from '../api';

const emit = defineEmits<{ 'logged-in': [username: string] }>();
const { t } = useI18n();
const username = ref('');
const password = ref('');
const errors = ref<{ username?: string; password?: string }>({});
const pending = ref(false);

async function submit() {
  errors.value = {};
  if (!username.value) errors.value.username = 'login.required';
  if (!password.value) errors.value.password = 'login.required';
  if (errors.value.username || errors.value.password) return;
  pending.value = true;
  try {
    const me = await login(username.value, password.value);
    emit('logged-in', me.username);
  } catch (e) {
    errors.value.password = e instanceof HttpError && e.status === 401 ? 'login.invalid' : 'login.network';
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <section aria-labelledby="login-title">
    <h1 id="login-title">{{ t('login.title') }}</h1>
    <form novalidate @submit.prevent="submit">
      <div class="field">
        <label for="username">{{ t('login.username') }}</label>
        <input id="username" v-model="username" autocomplete="username" required
          :aria-invalid="errors.username ? 'true' : 'false'"
          :aria-describedby="errors.username ? 'username-error' : undefined" />
        <p v-if="errors.username" id="username-error" class="error">{{ t(errors.username) }}</p>
      </div>
      <div class="field">
        <label for="password">{{ t('login.password') }}</label>
        <input id="password" v-model="password" type="password" autocomplete="current-password" required
          :aria-invalid="errors.password ? 'true' : 'false'"
          :aria-describedby="errors.password ? 'password-error' : undefined" />
        <p v-if="errors.password" id="password-error" class="error">{{ t(errors.password) }}</p>
      </div>
      <button type="submit" :disabled="pending">{{ pending ? t('login.pending') : t('login.submit') }}</button>
    </form>
  </section>
</template>
