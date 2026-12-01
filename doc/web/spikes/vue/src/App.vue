<script setup lang="ts">
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { setLocale, type Locale } from './i18n';
import { apiUrl, setApiUrl } from './api';
import LoginForm from './components/LoginForm.vue';
import ServiceList from './components/ServiceList.vue';
import xss from './fixtures/xss.json';

const { t, locale } = useI18n();
const user = ref<string | null>(null);
const urlDraft = ref(apiUrl.value);
const savedMsg = ref('');

function onLocale(e: Event) {
  setLocale((e.target as HTMLSelectElement).value as Locale);
}
function saveUrl() {
  setApiUrl(urlDraft.value);
  savedMsg.value = t('server.saved', { url: apiUrl.value });
}
</script>

<template>
  <header>
    <p><strong>{{ t('app.title') }}</strong></p>
    <div>
      <label for="lang">{{ t('app.language') }}</label>
      <select id="lang" :value="locale" @change="onLocale">
        <option value="fr" lang="fr">Français</option>
        <option value="en" lang="en">English</option>
      </select>
    </div>
  </header>
  <main>
    <form @submit.prevent="saveUrl">
      <fieldset>
        <legend>{{ t('server.legend') }}</legend>
        <div class="field">
          <label for="api-url">{{ t('server.label') }}</label>
          <p id="api-url-hint" class="hint">{{ t('server.hint') }}</p>
          <input id="api-url" v-model="urlDraft" type="url" aria-describedby="api-url-hint" />
        </div>
        <button type="submit">{{ t('server.save') }}</button>
        <p role="status">{{ savedMsg }}</p>
      </fieldset>
    </form>

    <LoginForm v-if="!user" @logged-in="user = $event" />
    <ServiceList v-else :username="user" @logged-out="user = null" />

    <section aria-labelledby="xss-title">
      <h2 id="xss-title">{{ t('xss.title') }}</h2>
      <p>{{ t('xss.intro') }}</p>
      <!-- Interpolation {{ }} = échappement automatique. v-html serait l'API dangereuse. -->
      <p><code data-testid="xss">{{ xss.payload }}</code></p>
    </section>
  </main>
</template>
