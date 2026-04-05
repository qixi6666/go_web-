/// <reference types="../../node_modules/.vue-global-types/vue_3.5_0_0_0.d.ts" />
import { computed, onMounted, ref } from 'vue';
import { ElMessage } from 'element-plus';
import axios from '../axios';
const form = ref({
    fromCurrency: '',
    toCurrency: '',
    amount: 1000,
});
const rates = ref([]);
const marketSnapshots = ref([]);
const result = ref(null);
const currencies = computed(() => [...new Set(rates.value.flatMap((rate) => [rate.fromCurrency, rate.toCurrency]))].sort());
const resultText = computed(() => {
    if (result.value === null) {
        return '';
    }
    return `${form.value.amount} ${form.value.fromCurrency} = ${result.value.toFixed(2)} ${form.value.toCurrency}`;
});
const loadData = async () => {
    try {
        const [rateResponse, snapshotResponse] = await Promise.all([
            axios.get('/exchangeRates'),
            axios.get('/marketSnapshots'),
        ]);
        rates.value = rateResponse.data;
        marketSnapshots.value = snapshotResponse.data;
        if (rates.value.length > 0) {
            form.value.fromCurrency = rates.value[0].fromCurrency;
            form.value.toCurrency = rates.value[0].toCurrency;
        }
    }
    catch (error) {
        console.error('Failed to load exchange data:', error);
        ElMessage.error('Failed to load exchange data');
    }
};
const exchange = () => {
    const matchedRate = rates.value.find((rate) => rate.fromCurrency === form.value.fromCurrency && rate.toCurrency === form.value.toCurrency);
    if (!matchedRate) {
        result.value = null;
        ElMessage.warning('No rate found for the selected pair');
        return;
    }
    result.value = form.value.amount * matchedRate.rate;
};
const formatDate = (value) => new Date(value).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
onMounted(loadData);
debugger; /* PartiallyEnd: #3632/scriptSetup.vue */
const __VLS_ctx = {};
let __VLS_components;
let __VLS_directives;
/** @type {__VLS_StyleScopedClasses['converter-card']} */ ;
/** @type {__VLS_StyleScopedClasses['converter-card']} */ ;
/** @type {__VLS_StyleScopedClasses['rates-card']} */ ;
/** @type {__VLS_StyleScopedClasses['market-card']} */ ;
/** @type {__VLS_StyleScopedClasses['rates-card']} */ ;
/** @type {__VLS_StyleScopedClasses['market-card']} */ ;
/** @type {__VLS_StyleScopedClasses['rate-grid']} */ ;
/** @type {__VLS_StyleScopedClasses['rate-card']} */ ;
/** @type {__VLS_StyleScopedClasses['market-item']} */ ;
/** @type {__VLS_StyleScopedClasses['market-item']} */ ;
/** @type {__VLS_StyleScopedClasses['rate-card']} */ ;
/** @type {__VLS_StyleScopedClasses['exchange-layout']} */ ;
// CSS variable injection 
// CSS variable injection end 
__VLS_asFunctionalElement(__VLS_intrinsicElements.section, __VLS_intrinsicElements.section)({
    ...{ class: "exchange-layout" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.article, __VLS_intrinsicElements.article)({
    ...{ class: "converter-card" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.p, __VLS_intrinsicElements.p)({
    ...{ class: "eyebrow" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.h1, __VLS_intrinsicElements.h1)({});
const __VLS_0 = {}.ElForm;
/** @type {[typeof __VLS_components.ElForm, typeof __VLS_components.elForm, typeof __VLS_components.ElForm, typeof __VLS_components.elForm, ]} */ ;
// @ts-ignore
const __VLS_1 = __VLS_asFunctionalComponent(__VLS_0, new __VLS_0({
    model: (__VLS_ctx.form),
    labelPosition: "top",
    ...{ class: "exchange-form" },
}));
const __VLS_2 = __VLS_1({
    model: (__VLS_ctx.form),
    labelPosition: "top",
    ...{ class: "exchange-form" },
}, ...__VLS_functionalComponentArgsRest(__VLS_1));
__VLS_3.slots.default;
const __VLS_4 = {}.ElFormItem;
/** @type {[typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, ]} */ ;
// @ts-ignore
const __VLS_5 = __VLS_asFunctionalComponent(__VLS_4, new __VLS_4({
    label: "From",
}));
const __VLS_6 = __VLS_5({
    label: "From",
}, ...__VLS_functionalComponentArgsRest(__VLS_5));
__VLS_7.slots.default;
const __VLS_8 = {}.ElSelect;
/** @type {[typeof __VLS_components.ElSelect, typeof __VLS_components.elSelect, typeof __VLS_components.ElSelect, typeof __VLS_components.elSelect, ]} */ ;
// @ts-ignore
const __VLS_9 = __VLS_asFunctionalComponent(__VLS_8, new __VLS_8({
    modelValue: (__VLS_ctx.form.fromCurrency),
    placeholder: "Select base currency",
}));
const __VLS_10 = __VLS_9({
    modelValue: (__VLS_ctx.form.fromCurrency),
    placeholder: "Select base currency",
}, ...__VLS_functionalComponentArgsRest(__VLS_9));
__VLS_11.slots.default;
for (const [currency] of __VLS_getVForSourceType((__VLS_ctx.currencies))) {
    const __VLS_12 = {}.ElOption;
    /** @type {[typeof __VLS_components.ElOption, typeof __VLS_components.elOption, ]} */ ;
    // @ts-ignore
    const __VLS_13 = __VLS_asFunctionalComponent(__VLS_12, new __VLS_12({
        key: (currency),
        label: (currency),
        value: (currency),
    }));
    const __VLS_14 = __VLS_13({
        key: (currency),
        label: (currency),
        value: (currency),
    }, ...__VLS_functionalComponentArgsRest(__VLS_13));
}
var __VLS_11;
var __VLS_7;
const __VLS_16 = {}.ElFormItem;
/** @type {[typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, ]} */ ;
// @ts-ignore
const __VLS_17 = __VLS_asFunctionalComponent(__VLS_16, new __VLS_16({
    label: "To",
}));
const __VLS_18 = __VLS_17({
    label: "To",
}, ...__VLS_functionalComponentArgsRest(__VLS_17));
__VLS_19.slots.default;
const __VLS_20 = {}.ElSelect;
/** @type {[typeof __VLS_components.ElSelect, typeof __VLS_components.elSelect, typeof __VLS_components.ElSelect, typeof __VLS_components.elSelect, ]} */ ;
// @ts-ignore
const __VLS_21 = __VLS_asFunctionalComponent(__VLS_20, new __VLS_20({
    modelValue: (__VLS_ctx.form.toCurrency),
    placeholder: "Select quote currency",
}));
const __VLS_22 = __VLS_21({
    modelValue: (__VLS_ctx.form.toCurrency),
    placeholder: "Select quote currency",
}, ...__VLS_functionalComponentArgsRest(__VLS_21));
__VLS_23.slots.default;
for (const [currency] of __VLS_getVForSourceType((__VLS_ctx.currencies))) {
    const __VLS_24 = {}.ElOption;
    /** @type {[typeof __VLS_components.ElOption, typeof __VLS_components.elOption, ]} */ ;
    // @ts-ignore
    const __VLS_25 = __VLS_asFunctionalComponent(__VLS_24, new __VLS_24({
        key: (currency),
        label: (currency),
        value: (currency),
    }));
    const __VLS_26 = __VLS_25({
        key: (currency),
        label: (currency),
        value: (currency),
    }, ...__VLS_functionalComponentArgsRest(__VLS_25));
}
var __VLS_23;
var __VLS_19;
const __VLS_28 = {}.ElFormItem;
/** @type {[typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, typeof __VLS_components.ElFormItem, typeof __VLS_components.elFormItem, ]} */ ;
// @ts-ignore
const __VLS_29 = __VLS_asFunctionalComponent(__VLS_28, new __VLS_28({
    label: "Amount",
}));
const __VLS_30 = __VLS_29({
    label: "Amount",
}, ...__VLS_functionalComponentArgsRest(__VLS_29));
__VLS_31.slots.default;
const __VLS_32 = {}.ElInputNumber;
/** @type {[typeof __VLS_components.ElInputNumber, typeof __VLS_components.elInputNumber, ]} */ ;
// @ts-ignore
const __VLS_33 = __VLS_asFunctionalComponent(__VLS_32, new __VLS_32({
    modelValue: (__VLS_ctx.form.amount),
    min: (0),
    step: (100),
}));
const __VLS_34 = __VLS_33({
    modelValue: (__VLS_ctx.form.amount),
    min: (0),
    step: (100),
}, ...__VLS_functionalComponentArgsRest(__VLS_33));
var __VLS_31;
const __VLS_36 = {}.ElButton;
/** @type {[typeof __VLS_components.ElButton, typeof __VLS_components.elButton, typeof __VLS_components.ElButton, typeof __VLS_components.elButton, ]} */ ;
// @ts-ignore
const __VLS_37 = __VLS_asFunctionalComponent(__VLS_36, new __VLS_36({
    ...{ 'onClick': {} },
    type: "primary",
    size: "large",
}));
const __VLS_38 = __VLS_37({
    ...{ 'onClick': {} },
    type: "primary",
    size: "large",
}, ...__VLS_functionalComponentArgsRest(__VLS_37));
let __VLS_40;
let __VLS_41;
let __VLS_42;
const __VLS_43 = {
    onClick: (__VLS_ctx.exchange)
};
__VLS_39.slots.default;
var __VLS_39;
var __VLS_3;
if (__VLS_ctx.resultText) {
    __VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
        ...{ class: "result-box" },
    });
    __VLS_asFunctionalElement(__VLS_intrinsicElements.strong, __VLS_intrinsicElements.strong)({});
    (__VLS_ctx.resultText);
}
__VLS_asFunctionalElement(__VLS_intrinsicElements.article, __VLS_intrinsicElements.article)({
    ...{ class: "rates-card" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
    ...{ class: "section-head" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({});
__VLS_asFunctionalElement(__VLS_intrinsicElements.p, __VLS_intrinsicElements.p)({
    ...{ class: "eyebrow" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.h2, __VLS_intrinsicElements.h2)({});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
    ...{ class: "rate-grid" },
});
for (const [rate] of __VLS_getVForSourceType((__VLS_ctx.rates))) {
    __VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
        key: (rate.id),
        ...{ class: "rate-card" },
    });
    __VLS_asFunctionalElement(__VLS_intrinsicElements.span, __VLS_intrinsicElements.span)({});
    (rate.fromCurrency);
    (rate.toCurrency);
    __VLS_asFunctionalElement(__VLS_intrinsicElements.strong, __VLS_intrinsicElements.strong)({});
    (rate.rate.toFixed(3));
    __VLS_asFunctionalElement(__VLS_intrinsicElements.small, __VLS_intrinsicElements.small)({});
    (__VLS_ctx.formatDate(rate.date));
}
__VLS_asFunctionalElement(__VLS_intrinsicElements.article, __VLS_intrinsicElements.article)({
    ...{ class: "market-card" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
    ...{ class: "section-head" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({});
__VLS_asFunctionalElement(__VLS_intrinsicElements.p, __VLS_intrinsicElements.p)({
    ...{ class: "eyebrow" },
});
__VLS_asFunctionalElement(__VLS_intrinsicElements.h2, __VLS_intrinsicElements.h2)({});
__VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
    ...{ class: "market-list" },
});
for (const [item] of __VLS_getVForSourceType((__VLS_ctx.marketSnapshots))) {
    __VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
        key: (item.id),
        ...{ class: "market-item" },
    });
    __VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({});
    __VLS_asFunctionalElement(__VLS_intrinsicElements.strong, __VLS_intrinsicElements.strong)({});
    (item.name);
    __VLS_asFunctionalElement(__VLS_intrinsicElements.p, __VLS_intrinsicElements.p)({});
    (item.category);
    (item.description);
    __VLS_asFunctionalElement(__VLS_intrinsicElements.div, __VLS_intrinsicElements.div)({
        ...{ class: "market-value" },
    });
    __VLS_asFunctionalElement(__VLS_intrinsicElements.span, __VLS_intrinsicElements.span)({});
    (item.value.toLocaleString());
    (item.unit);
    __VLS_asFunctionalElement(__VLS_intrinsicElements.small, __VLS_intrinsicElements.small)({
        ...{ class: (item.changePercent >= 0 ? 'up' : 'down') },
    });
    (item.changePercent >= 0 ? '+' : '');
    (item.changePercent.toFixed(2));
}
/** @type {__VLS_StyleScopedClasses['exchange-layout']} */ ;
/** @type {__VLS_StyleScopedClasses['converter-card']} */ ;
/** @type {__VLS_StyleScopedClasses['eyebrow']} */ ;
/** @type {__VLS_StyleScopedClasses['exchange-form']} */ ;
/** @type {__VLS_StyleScopedClasses['result-box']} */ ;
/** @type {__VLS_StyleScopedClasses['rates-card']} */ ;
/** @type {__VLS_StyleScopedClasses['section-head']} */ ;
/** @type {__VLS_StyleScopedClasses['eyebrow']} */ ;
/** @type {__VLS_StyleScopedClasses['rate-grid']} */ ;
/** @type {__VLS_StyleScopedClasses['rate-card']} */ ;
/** @type {__VLS_StyleScopedClasses['market-card']} */ ;
/** @type {__VLS_StyleScopedClasses['section-head']} */ ;
/** @type {__VLS_StyleScopedClasses['eyebrow']} */ ;
/** @type {__VLS_StyleScopedClasses['market-list']} */ ;
/** @type {__VLS_StyleScopedClasses['market-item']} */ ;
/** @type {__VLS_StyleScopedClasses['market-value']} */ ;
var __VLS_dollars;
const __VLS_self = (await import('vue')).defineComponent({
    setup() {
        return {
            form: form,
            rates: rates,
            marketSnapshots: marketSnapshots,
            currencies: currencies,
            resultText: resultText,
            exchange: exchange,
            formatDate: formatDate,
        };
    },
});
export default (await import('vue')).defineComponent({
    setup() {
        return {};
    },
});
; /* PartiallyEnd: #4569/main.vue */
