<template>
  <section class="auth-shell">
    <div class="auth-card">
      <p class="eyebrow">Account access</p>
      <h1>Login</h1>
      <p class="intro">Sign in to like articles and publish your own market notes.</p>

      <el-form :model="form" label-position="top" @submit.prevent="login">
        <el-form-item label="Username">
          <el-input v-model="form.username" placeholder="Enter your username" />
        </el-form-item>
        <el-form-item label="Password">
          <el-input v-model="form.password" type="password" show-password placeholder="Enter your password" />
        </el-form-item>
        <el-button type="primary" native-type="submit" class="submit-btn">Login</el-button>
      </el-form>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { useAuthStore } from '../store/auth';

const form = ref({
  username: '',
  password: '',
});

const authStore = useAuthStore();
const router = useRouter();

const login = async () => {
  try {
    await authStore.login(form.value.username, form.value.password);
    router.push({ name: 'News' });
  } catch (error) {
    console.error('Login failed:', error);
    ElMessage.error('Login failed. Please check your username and password.');
  }
};
</script>

<style scoped>
.auth-shell {
  display: grid;
  place-items: center;
  min-height: calc(100vh - 140px);
}

.auth-card {
  width: min(460px, 100%);
  padding: 30px;
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid rgba(19, 61, 52, 0.08);
  box-shadow: 0 20px 42px rgba(19, 61, 52, 0.08);
}

.eyebrow {
  margin: 0;
  text-transform: uppercase;
  letter-spacing: 0.14em;
  font-size: 11px;
  color: #6a7d76;
}

.auth-card h1 {
  margin: 8px 0 10px;
}

.intro {
  margin: 0 0 24px;
  color: #667871;
}

.submit-btn {
  width: 100%;
  min-height: 44px;
}
</style>
