<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { fetchAbout, logout, type About } from '../api';

defineProps<{ username: string }>();
const emit = defineEmits<{ 'logged-out': [] }>();
const { t } = useI18n();
const about = ref<About | null>(null);
const failed = ref(false);

onMounted(async () => {
  try { about.value = await fetchAbout(); } catch { failed.value = true; }
});

async function signOut() {
  try { await logout(); } finally { emit('logged-out'); }
}
</script>

<template>
  <section aria-labelledby="services-title">
    <h1 id="services-title">{{ t('services.title') }}</h1>
    <p>{{ t('services.welcome', { name: username }) }}</p>
    <button type="button" @click="signOut">{{ t('services.logout') }}</button>
    <p v-if="failed" role="alert" class="error">{{ t('services.error') }}</p>
    <p v-else-if="!about" role="status">{{ t('services.loading') }}</p>
    <template v-else>
      <p class="hint">{{ t('services.version', { v: about.version }) }}</p>
      <ul>
        <li v-for="s in about.services" :key="s.name">
          <h2>{{ s.name }}</h2>
          <p>{{ t('services.auth', { mode: s.auth }) }}</p>
          <h3>{{ t('services.actions') }}</h3>
          <ul v-if="s.actions.length">
            <li v-for="a in s.actions" :key="a.name"><code>{{ a.name }}</code> — {{ a.description }}</li>
          </ul>
          <p v-else>{{ t('services.none') }}</p>
          <h3>{{ t('services.reactions') }}</h3>
          <ul v-if="s.reactions.length">
            <li v-for="r in s.reactions" :key="r.name"><code>{{ r.name }}</code> — {{ r.description }}</li>
          </ul>
          <p v-else>{{ t('services.none') }}</p>
        </li>
      </ul>
    </template>
  </section>
</template>
