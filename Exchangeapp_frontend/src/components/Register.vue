<template>
  <section class="auth-shell">
    <div class="auth-card">
      <p class="eyebrow">Create account</p>
      <h1>Register</h1>
      <p class="intro">Create an account to publish articles, save your session and interact with the feed.</p>

      <el-form :model="form" label-position="top" @submit.prevent="register">
        <el-form-item label="Username">
          <el-input v-model="form.username" placeholder="Choose a username" />
        </el-form-item>
        <el-form-item label="Password">
          <el-input v-model="form.password" type="password" show-password placeholder="Create a password" />
        </el-form-item>
        <el-button type="primary" native-type="submit" class="submit-btn">Register</el-button>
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

const register = async () => {
  try {
    await authStore.register(form.value.username, form.value.password);
    router.push({ name: 'News' });
  } catch (error) {
    console.error('Register failed:', error);
    ElMessage.error('Register failed. Please try another username.');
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
