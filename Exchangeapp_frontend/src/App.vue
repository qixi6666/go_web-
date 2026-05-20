<template>
  <div class="app-shell">
    <header class="topbar">
      <div class="brand" @click="router.push({ name: 'Home' })">
        <span class="brand-mark">FX</span>
        <div>
          <strong>Exchange Desk</strong>
          <p>Rates, market pulse and community articles</p>
        </div>
      </div>

      <nav class="nav-links">
        <button
          v-for="item in menuItems"
          :key="item.routeName"
          :class="['nav-link', { active: activeRouteName === item.routeName }]"
          @click="router.push({ name: item.routeName })"
        >
          {{ item.label }}
        </button>
      </nav>

      <div class="auth-actions">
        <template v-if="authStore.isAuthenticated">
          <button class="ghost-btn" @click="router.push({ name: 'News' })">Write</button>
          <button class="primary-btn" @click="logout">Logout</button>
        </template>
        <template v-else>
          <button class="ghost-btn" @click="router.push({ name: 'Login' })">Login</button>
          <button class="primary-btn" @click="router.push({ name: 'Register' })">Register</button>
        </template>
      </div>
    </header>

    <main class="page-body">
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from './store/auth';

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();

const menuItems = [
  { routeName: 'Home', label: 'Overview' },
  { routeName: 'CurrencyExchange', label: 'Exchange' },
  { routeName: 'News', label: 'Articles' },
];

const activeRouteName = computed(() => route.name?.toString() || 'Home');

const logout = async () => {
  await authStore.logout();
  router.push({ name: 'Home' });
};
</script>

<style scoped>
:global(body) {
  margin: 0;
  font-family: "Trebuchet MS", "Segoe UI", sans-serif;
  background:
    radial-gradient(circle at top left, rgba(255, 211, 163, 0.35), transparent 32%),
    linear-gradient(180deg, #f7efe7 0%, #fffdf8 45%, #eef5f2 100%);
  color: #16342c;
}

:global(*) {
  box-sizing: border-box;
}

.app-shell {
  min-height: 100vh;
}

.topbar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  padding: 18px 28px;
  backdrop-filter: blur(16px);
  background: rgba(255, 250, 244, 0.88);
  border-bottom: 1px solid rgba(22, 52, 44, 0.08);
}

.brand {
  display: flex;
  align-items: center;
  gap: 14px;
  cursor: pointer;
}

.brand strong {
  display: block;
  font-size: 18px;
}

.brand p {
  margin: 2px 0 0;
  font-size: 12px;
  color: #5f746d;
}

.brand-mark {
  display: grid;
  place-items: center;
  width: 42px;
  height: 42px;
  border-radius: 14px;
  background: linear-gradient(135deg, #1f6a59, #e28f44);
  color: #fff;
  font-weight: 700;
}

.nav-links {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.nav-link,
.ghost-btn,
.primary-btn {
  border: none;
  border-radius: 999px;
  padding: 10px 16px;
  font-size: 14px;
  cursor: pointer;
  transition: transform 0.2s ease, box-shadow 0.2s ease, background 0.2s ease;
}

.nav-link {
  background: transparent;
  color: #37584f;
}

.nav-link.active,
.nav-link:hover,
.ghost-btn:hover,
.primary-btn:hover {
  transform: translateY(-1px);
}

.nav-link.active {
  background: rgba(31, 106, 89, 0.12);
  color: #143d33;
}

.auth-actions {
  display: flex;
  gap: 10px;
}

.ghost-btn {
  background: rgba(255, 255, 255, 0.75);
  color: #143d33;
  box-shadow: inset 0 0 0 1px rgba(20, 61, 51, 0.12);
}

.primary-btn {
  background: linear-gradient(135deg, #173f36, #285a4e);
  color: #fff;
  box-shadow: 0 10px 24px rgba(23, 63, 54, 0.18);
}

.page-body {
  padding: 24px;
}

@media (max-width: 900px) {
  .topbar {
    flex-direction: column;
    align-items: flex-start;
  }

  .auth-actions {
    width: 100%;
  }

  .ghost-btn,
  .primary-btn {
    flex: 1;
  }
}
</style>
