<template>
  <section class="exchange-layout">
    <article class="converter-card">
      <p class="eyebrow">Conversion tool</p>
      <h1>FX converter</h1>
      <el-form :model="form" label-position="top" class="exchange-form">
        <el-form-item label="From">
          <el-select v-model="form.fromCurrency" placeholder="Select base currency">
            <el-option v-for="currency in currencies" :key="currency" :label="currency" :value="currency" />
          </el-select>
        </el-form-item>
        <el-form-item label="To">
          <el-select v-model="form.toCurrency" placeholder="Select quote currency">
            <el-option v-for="currency in currencies" :key="currency" :label="currency" :value="currency" />
          </el-select>
        </el-form-item>
        <el-form-item label="Amount">
          <el-input-number v-model="form.amount" :min="0" :step="100" />
        </el-form-item>
        <el-button type="primary" size="large" @click="exchange">Convert</el-button>
      </el-form>

      <div v-if="resultText" class="result-box">
        <strong>{{ resultText }}</strong>
      </div>
    </article>

    <article class="rates-card">
      <div class="section-head">
        <div>
          <p class="eyebrow">Reference data</p>
          <h2>Available exchange rates</h2>
        </div>
      </div>
      <div class="rate-grid">
        <div v-for="rate in rates" :key="rate.id" class="rate-card">
          <span>{{ rate.fromCurrency }}/{{ rate.toCurrency }}</span>
          <strong>{{ rate.rate.toFixed(3) }}</strong>
          <small>{{ formatDate(rate.date) }}</small>
        </div>
      </div>
    </article>

    <article class="market-card">
      <div class="section-head">
        <div>
          <p class="eyebrow">Broader market</p>
          <h2>Extra data points</h2>
        </div>
      </div>
      <div class="market-list">
        <div v-for="item in marketSnapshots" :key="item.id" class="market-item">
          <div>
            <strong>{{ item.name }}</strong>
            <p>{{ item.category }} - {{ item.description }}</p>
          </div>
          <div class="market-value">
            <span>{{ item.value.toLocaleString() }} {{ item.unit }}</span>
            <small :class="item.changePercent >= 0 ? 'up' : 'down'">
              {{ item.changePercent >= 0 ? '+' : '' }}{{ item.changePercent.toFixed(2) }}%
            </small>
          </div>
        </div>
      </div>
    </article>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { ElMessage } from 'element-plus';
import axios from '../axios';
import type { ExchangeRate, MarketSnapshot } from '../types/Article';

const form = ref({
  fromCurrency: '',
  toCurrency: '',
  amount: 1000,
});

const rates = ref<ExchangeRate[]>([]);
const marketSnapshots = ref<MarketSnapshot[]>([]);
const result = ref<number | null>(null);

const currencies = computed(() =>
  [...new Set(rates.value.flatMap((rate) => [rate.fromCurrency, rate.toCurrency]))].sort()
);

const resultText = computed(() => {
  if (result.value === null) {
    return '';
  }
  return `${form.value.amount} ${form.value.fromCurrency} = ${result.value.toFixed(2)} ${form.value.toCurrency}`;
});

const loadData = async () => {
  try {
    const [rateResponse, snapshotResponse] = await Promise.all([
      axios.get<ExchangeRate[]>('/exchangeRates'),
      axios.get<MarketSnapshot[]>('/marketSnapshots'),
    ]);
    rates.value = rateResponse.data;
    marketSnapshots.value = snapshotResponse.data;

    if (rates.value.length > 0) {
      form.value.fromCurrency = rates.value[0].fromCurrency;
      form.value.toCurrency = rates.value[0].toCurrency;
    }
  } catch (error) {
    console.error('Failed to load exchange data:', error);
    ElMessage.error('Failed to load exchange data');
  }
};

const exchange = () => {
  const matchedRate = rates.value.find(
    (rate) => rate.fromCurrency === form.value.fromCurrency && rate.toCurrency === form.value.toCurrency
  );

  if (!matchedRate) {
    result.value = null;
    ElMessage.warning('No rate found for the selected pair');
    return;
  }

  result.value = form.value.amount * matchedRate.rate;
};

const formatDate = (value: string) =>
  new Date(value).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });

onMounted(loadData);
</script>

<style scoped>
.exchange-layout {
  display: grid;
  grid-template-columns: 380px 1fr;
  gap: 22px;
  align-items: start;
}

.converter-card,
.rates-card,
.market-card {
  border-radius: 28px;
  padding: 28px;
  background: rgba(255, 255, 255, 0.84);
  border: 1px solid rgba(21, 61, 52, 0.08);
  box-shadow: 0 20px 40px rgba(21, 61, 52, 0.08);
}

.converter-card {
  background:
    linear-gradient(180deg, rgba(21, 61, 52, 0.96), rgba(33, 90, 76, 0.92)),
    #18463d;
  color: #fff;
}

.converter-card h1,
.rates-card h2,
.market-card h2 {
  margin: 6px 0 0;
}

.eyebrow {
  margin: 0;
  text-transform: uppercase;
  letter-spacing: 0.14em;
  font-size: 11px;
  opacity: 0.75;
}

.exchange-form {
  margin-top: 20px;
}

.result-box {
  margin-top: 20px;
  padding: 18px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.12);
}

.rates-card,
.market-card {
  display: grid;
  gap: 18px;
}

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: end;
}

.rate-grid,
.market-list {
  display: grid;
  gap: 14px;
}

.rate-grid {
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
}

.rate-card,
.market-item {
  border-radius: 18px;
  padding: 16px;
  background: #f5f6f0;
}

.rate-card {
  display: grid;
  gap: 8px;
}

.market-item {
  display: flex;
  justify-content: space-between;
  gap: 16px;
}

.market-item p,
.rate-card small {
  margin: 6px 0 0;
  color: #657871;
}

.market-value {
  text-align: right;
}

.up {
  color: #0c8b5b;
}

.down {
  color: #b04e40;
}

@media (max-width: 980px) {
  .exchange-layout {
    grid-template-columns: 1fr;
  }
}
</style>
