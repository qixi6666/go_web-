<template>
  <section class="home-grid">
    <article class="hero-card">
      <p class="eyebrow">Market board</p>
      <h1>One small workspace for exchange rates, market snapshots and user-submitted articles.</h1>
      <p class="hero-copy">
        Track reference rates, scan market momentum and publish your own write-up without leaving the app.
      </p>
      <div class="hero-actions">
        <button class="primary-action" @click="router.push({ name: 'CurrencyExchange' })">Open exchange panel</button>
        <button class="secondary-action" @click="router.push({ name: 'News' })">Browse articles</button>
      </div>
    </article>

    <article class="panel-card">
      <div class="section-head">
        <div>
          <p class="eyebrow">Reference rates</p>
          <h2>Popular pairs</h2>
        </div>
        <span>{{ exchangeRates.length }} pairs</span>
      </div>
      <div class="rate-list">
        <div v-for="rate in featuredRates" :key="rate.id" class="rate-item">
          <div>
            <strong>{{ rate.fromCurrency }}/{{ rate.toCurrency }}</strong>
            <p>{{ formatDate(rate.date) }}</p>
          </div>
          <span>{{ rate.rate.toFixed(3) }}</span>
        </div>
      </div>
    </article>

    <article class="panel-card">
      <div class="section-head">
        <div>
          <p class="eyebrow">Market pulse</p>
          <h2>Snapshots</h2>
        </div>
      </div>
      <div class="snapshot-list">
        <div v-for="item in marketSnapshots.slice(0, 4)" :key="item.id" class="snapshot-item">
          <div>
            <strong>{{ item.name }}</strong>
            <p>{{ item.description }}</p>
          </div>
          <div class="snapshot-value">
            <span>{{ formatValue(item) }}</span>
            <small :class="item.changePercent >= 0 ? 'up' : 'down'">
              {{ item.changePercent >= 0 ? '+' : '' }}{{ item.changePercent.toFixed(2) }}%
            </small>
          </div>
        </div>
      </div>
    </article>

    <article class="panel-card latest-card">
      <div class="section-head">
        <div>
          <p class="eyebrow">Community desk</p>
          <h2>Latest article</h2>
        </div>
      </div>
      <div v-if="latestArticle" class="latest-article">
        <span class="article-chip">{{ latestArticle.category }}</span>
        <h3>{{ latestArticle.title }}</h3>
        <p>{{ latestArticle.preview }}</p>
        <footer>
          <span>By {{ latestArticle.author }}</span>
          <button class="link-btn" @click="router.push({ name: 'NewsDetail', params: { id: latestArticle.id } })">
            Read article
          </button>
        </footer>
      </div>
      <p v-else class="empty-text">No articles yet. Log in and publish the first one.</p>
    </article>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import axios from '../axios';
import type { Article, ExchangeRate, MarketSnapshot } from '../types/Article';

const router = useRouter();
const exchangeRates = ref<ExchangeRate[]>([]);
const marketSnapshots = ref<MarketSnapshot[]>([]);
const articles = ref<Article[]>([]);

const featuredRates = computed(() => exchangeRates.value.slice(0, 4));
const latestArticle = computed(() => articles.value[0] ?? null);

const loadDashboard = async () => {
  try {
    const [rateResponse, snapshotResponse, articleResponse] = await Promise.all([
      axios.get<ExchangeRate[]>('/exchangeRates'),
      axios.get<MarketSnapshot[]>('/marketSnapshots'),
      axios.get<Article[]>('/articles'),
    ]);
    exchangeRates.value = rateResponse.data;
    marketSnapshots.value = snapshotResponse.data;
    articles.value = articleResponse.data;
  } catch (error) {
    console.error('Failed to load dashboard data:', error);
  }
};

const formatDate = (value: string) =>
  new Date(value).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });

const formatValue = (snapshot: MarketSnapshot) => `${snapshot.value.toLocaleString()} ${snapshot.unit}`;

onMounted(loadDashboard);
</script>

<style scoped>
.home-grid {
  display: grid;
  grid-template-columns: 1.35fr 1fr;
  gap: 22px;
  align-items: start;
}

.hero-card,
.panel-card {
  border-radius: 28px;
  padding: 28px;
  background: rgba(255, 255, 255, 0.78);
  box-shadow: 0 18px 48px rgba(25, 59, 51, 0.08);
  border: 1px solid rgba(18, 63, 53, 0.08);
}

.hero-card {
  min-height: 320px;
  background:
    linear-gradient(135deg, rgba(29, 85, 72, 0.96), rgba(32, 60, 90, 0.88)),
    #1f5649;
  color: #fff;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.hero-card h1 {
  font-size: clamp(32px, 4vw, 52px);
  line-height: 1.05;
  margin: 12px 0 16px;
  max-width: 10ch;
}

.eyebrow {
  margin: 0;
  text-transform: uppercase;
  letter-spacing: 0.14em;
  font-size: 11px;
  opacity: 0.78;
}

.hero-copy {
  max-width: 56ch;
  color: rgba(255, 255, 255, 0.84);
}

.hero-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.primary-action,
.secondary-action,
.link-btn {
  border: none;
  cursor: pointer;
}

.primary-action,
.secondary-action {
  border-radius: 999px;
  padding: 12px 18px;
  font-weight: 600;
}

.primary-action {
  background: #ffd8a8;
  color: #15352d;
}

.secondary-action {
  background: rgba(255, 255, 255, 0.12);
  color: #fff;
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.18);
}

.section-head {
  display: flex;
  align-items: start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}

.section-head h2,
.latest-article h3 {
  margin: 6px 0 0;
}

.rate-list,
.snapshot-list {
  display: grid;
  gap: 14px;
}

.rate-item,
.snapshot-item {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 18px;
  border-radius: 18px;
  background: #f7f7f1;
}

.rate-item p,
.snapshot-item p,
.latest-article p,
.empty-text {
  margin: 6px 0 0;
  color: #64766f;
}

.snapshot-value {
  text-align: right;
}

.up {
  color: #0e8d5b;
}

.down {
  color: #b04e40;
}

.article-chip {
  display: inline-flex;
  padding: 6px 10px;
  border-radius: 999px;
  background: rgba(226, 143, 68, 0.15);
  color: #8f4e16;
  font-size: 12px;
  font-weight: 700;
}

.latest-article footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  margin-top: 20px;
}

.link-btn {
  padding: 0;
  background: transparent;
  color: #1d5e50;
  font-weight: 700;
}

@media (max-width: 980px) {
  .home-grid {
    grid-template-columns: 1fr;
  }
}
</style>
