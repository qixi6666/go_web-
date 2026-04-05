<template>
  <section v-if="article" class="detail-shell">
    <article class="detail-card">
      <div class="meta-row">
        <span class="chip">{{ article.category }}</span>
        <span>{{ formatDate(article.createdAt) }}</span>
      </div>
      <h1>{{ article.title }}</h1>
      <p class="subtitle">By {{ article.author }}</p>
      <div class="content-body">{{ article.content }}</div>
    </article>

    <aside class="side-card">
      <p class="eyebrow">Engagement</p>
      <h2>{{ likes }}</h2>
      <p class="side-copy">Readers who liked this article.</p>
      <button class="like-btn" @click="likeArticle">Like article</button>
    </aside>
  </section>

  <div v-else class="empty-state">Article not found.</div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import axios from '../axios';
import { useAuthStore } from '../store/auth';
import type { Article, Like } from '../types/Article';

const article = ref<Article | null>(null);
const likes = ref<number>(0);

const route = useRoute();
const router = useRouter();
const authStore = useAuthStore();

const articleId = route.params.id;

const fetchArticle = async () => {
  try {
    const response = await axios.get<Article>(`/articles/${articleId}`);
    article.value = response.data;
  } catch (error) {
    console.error('Failed to load article:', error);
    ElMessage.error('Failed to load article');
  }
};

const fetchLikes = async () => {
  try {
    const response = await axios.get<Like>(`/articles/${articleId}/like`);
    likes.value = Number(response.data.likes);
  } catch (error) {
    console.error('Failed to load likes:', error);
  }
};

const likeArticle = async () => {
  if (!authStore.isAuthenticated) {
    ElMessage.warning('Please login before liking an article');
    router.push({ name: 'Login' });
    return;
  }

  try {
    const response = await axios.post<Like>(`/articles/${articleId}/like`);
    likes.value = Number(response.data.likes);
  } catch (error) {
    console.error('Failed to like article:', error);
    ElMessage.error('Failed to like article');
  }
};

const formatDate = (value: string) =>
  new Date(value).toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' });

onMounted(async () => {
  await Promise.all([fetchArticle(), fetchLikes()]);
});
</script>

<style scoped>
.detail-shell {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 22px;
  align-items: start;
}

.detail-card,
.side-card,
.empty-state {
  border-radius: 28px;
  padding: 28px;
  background: rgba(255, 255, 255, 0.84);
  border: 1px solid rgba(19, 61, 52, 0.08);
  box-shadow: 0 20px 40px rgba(19, 61, 52, 0.08);
}

.meta-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  color: #5b7068;
  font-size: 14px;
}

.chip {
  display: inline-flex;
  align-items: center;
  padding: 6px 10px;
  border-radius: 999px;
  background: rgba(222, 138, 64, 0.16);
  color: #8a501a;
  font-weight: 700;
}

.detail-card h1 {
  margin: 18px 0 8px;
  font-size: clamp(30px, 4vw, 46px);
}

.subtitle,
.side-copy,
.eyebrow,
.empty-state {
  color: #667871;
}

.content-body {
  margin-top: 24px;
  line-height: 1.9;
  white-space: pre-wrap;
  color: #17382f;
}

.eyebrow {
  margin: 0;
  text-transform: uppercase;
  letter-spacing: 0.14em;
  font-size: 11px;
}

.side-card h2 {
  margin: 12px 0 8px;
  font-size: 52px;
}

.like-btn {
  width: 100%;
  margin-top: 18px;
  padding: 14px 18px;
  border: none;
  border-radius: 18px;
  cursor: pointer;
  background: linear-gradient(135deg, #1f6a59, #de8a40);
  color: #fff;
  font-weight: 700;
}

@media (max-width: 900px) {
  .detail-shell {
    grid-template-columns: 1fr;
  }
}
</style>
