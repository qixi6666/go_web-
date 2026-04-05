<template>
  <section class="news-layout">
    <aside class="composer-panel">
      <div class="composer-header">
        <p class="eyebrow">Community publishing</p>
        <h2>Share an article</h2>
      </div>
      <p class="composer-copy">
        Logged-in users can submit their own article. The author is taken from the current account automatically.
      </p>
      <button class="publish-btn" @click="openPublishPanel">
        {{ authStore.isAuthenticated ? 'Write a new article' : 'Login to publish' }}
      </button>
    </aside>

    <div class="news-column">
      <div class="list-header">
        <div>
          <p class="eyebrow">Latest posts</p>
          <h1>Articles from the desk</h1>
        </div>
        <span>{{ articles.length }} articles</span>
      </div>

      <article v-for="article in articles" :key="article.id" class="article-card">
        <div class="card-top">
          <span class="tag">{{ article.category }}</span>
          <span class="meta">{{ formatDate(article.createdAt) }}</span>
        </div>
        <h2>{{ article.title }}</h2>
        <p class="preview">{{ article.preview }}</p>
        <footer class="card-footer">
          <span>By {{ article.author }}</span>
          <button class="link-btn" @click="viewDetail(article.id)">Read more</button>
        </footer>
      </article>
    </div>

    <el-dialog v-model="dialogVisible" title="Publish article" width="680px">
      <el-form :model="form" label-position="top">
        <el-form-item label="Title">
          <el-input v-model="form.title" maxlength="80" show-word-limit placeholder="Example: How I watch USD/CNY this week" />
        </el-form-item>
        <el-form-item label="Category">
          <el-input v-model="form.category" maxlength="20" placeholder="FX / Macro / Trade" />
        </el-form-item>
        <el-form-item label="Preview">
          <el-input
            v-model="form.preview"
            type="textarea"
            :rows="3"
            maxlength="160"
            show-word-limit
            placeholder="Short summary shown in the article list"
          />
        </el-form-item>
        <el-form-item label="Content">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="10"
            maxlength="4000"
            show-word-limit
            placeholder="Write your article here"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">Cancel</el-button>
        <el-button type="primary" :loading="submitting" @click="submitArticle">Publish</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import axios from '../axios';
import { useAuthStore } from '../store/auth';
import type { Article } from '../types/Article';

const router = useRouter();
const authStore = useAuthStore();
const articles = ref<Article[]>([]);
const dialogVisible = ref(false);
const submitting = ref(false);
const form = ref({
  title: '',
  category: 'FX',
  preview: '',
  content: '',
});

const fetchArticles = async () => {
  try {
    const response = await axios.get<Article[]>('/articles');
    articles.value = response.data;
  } catch (error) {
    console.error('Failed to load articles:', error);
    ElMessage.error('Failed to load articles');
  }
};

const resetForm = () => {
  form.value = {
    title: '',
    category: 'FX',
    preview: '',
    content: '',
  };
};

const openPublishPanel = () => {
  if (!authStore.isAuthenticated) {
    router.push({ name: 'Login' });
    return;
  }
  dialogVisible.value = true;
};

const submitArticle = async () => {
  if (!form.value.title.trim() || !form.value.content.trim()) {
    ElMessage.warning('Title and content are required');
    return;
  }

  submitting.value = true;
  try {
    await axios.post('/articles', form.value);
    ElMessage.success('Article published');
    dialogVisible.value = false;
    resetForm();
    await fetchArticles();
  } catch (error) {
    console.error('Failed to publish article:', error);
    ElMessage.error('Publishing failed');
  } finally {
    submitting.value = false;
  }
};

const viewDetail = (id: number) => {
  router.push({ name: 'NewsDetail', params: { id } });
};

const formatDate = (value: string) =>
  new Date(value).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });

onMounted(fetchArticles);
</script>

<style scoped>
.news-layout {
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 22px;
  align-items: start;
}

.composer-panel,
.article-card {
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.82);
  border: 1px solid rgba(25, 67, 58, 0.08);
  box-shadow: 0 18px 36px rgba(18, 49, 42, 0.08);
}

.composer-panel {
  position: sticky;
  top: 96px;
  padding: 24px;
  background:
    linear-gradient(180deg, rgba(255, 242, 226, 0.96), rgba(255, 255, 255, 0.9));
}

.composer-header h2,
.list-header h1,
.article-card h2 {
  margin: 6px 0 0;
}

.composer-copy,
.preview,
.meta {
  color: #63756e;
}

.publish-btn,
.link-btn {
  border: none;
  cursor: pointer;
}

.publish-btn {
  width: 100%;
  margin-top: 22px;
  padding: 14px 18px;
  border-radius: 18px;
  background: linear-gradient(135deg, #1f6a59, #de8a40);
  color: #fff;
  font-weight: 700;
}

.news-column {
  display: grid;
  gap: 18px;
}

.list-header {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 16px;
  padding: 0 4px;
}

.article-card {
  padding: 24px;
}

.card-top,
.card-footer {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: center;
}

.tag {
  display: inline-flex;
  padding: 6px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
  background: rgba(31, 106, 89, 0.12);
  color: #1a5447;
}

.preview {
  line-height: 1.7;
}

.card-footer {
  margin-top: 18px;
}

.link-btn {
  padding: 0;
  background: transparent;
  color: #d06b21;
  font-weight: 700;
}

.eyebrow {
  margin: 0;
  text-transform: uppercase;
  letter-spacing: 0.14em;
  font-size: 11px;
  color: #6f7f78;
}

@media (max-width: 920px) {
  .news-layout {
    grid-template-columns: 1fr;
  }

  .composer-panel {
    position: static;
  }
}
</style>
