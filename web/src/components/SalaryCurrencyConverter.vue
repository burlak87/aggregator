<script lang="ts">
type RateResponse = {
  result: string
  base_code: string
  time_last_update_utc: string
  rates: Record<string, number>
}

const rateCache = new Map<string, RateResponse>()
</script>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'

const props = defineProps<{
  salary?: number
  salaryMax?: number
  currency?: string
  compact?: boolean
}>()

const targets = ['RUB', 'USD', 'EUR', 'KZT', 'BYN', 'UAH'] as const
const targetCurrency = ref('')
const converted = ref('')
const rateDate = ref('')
const loading = ref(false)
const error = ref('')

const sourceCurrency = computed(() => normalizeCurrency(props.currency))
const hasSalary = computed(() => Boolean(props.salary || props.salaryMax))
const visibleTargets = computed(() => {
  const source = sourceCurrency.value
  return source && !targets.includes(source as (typeof targets)[number])
    ? [source, ...targets]
    : targets
})

watch(
  sourceCurrency,
  (source) => {
    targetCurrency.value = source
  },
  { immediate: true },
)

watch(
  () => [props.salary, props.salaryMax, props.currency, targetCurrency.value],
  () => {
    void convertSalary()
  },
  { immediate: true },
)

async function convertSalary() {
  converted.value = ''
  rateDate.value = ''
  error.value = ''

  const source = sourceCurrency.value
  if (!hasSalary.value || !source) return
  if (targetCurrency.value === source) {
    converted.value = formatSalary(props.salary, props.salaryMax, source)
    return
  }

  loading.value = true
  try {
    const rates = await loadRates(source)
    const rate = rates.rates[targetCurrency.value]
    if (!rate) {
      error.value = 'Нет курса'
      return
    }
    converted.value = formatSalary(
      props.salary ? Math.round(props.salary * rate) : undefined,
      props.salaryMax ? Math.round(props.salaryMax * rate) : undefined,
      targetCurrency.value,
    )
    rateDate.value = formatRateDate(rates.time_last_update_utc)
  } catch {
    error.value = 'Курс недоступен'
  } finally {
    loading.value = false
  }
}

async function loadRates(base: string) {
  const cached = rateCache.get(base)
  if (cached) return cached

  const response = await fetch(`https://open.er-api.com/v6/latest/${encodeURIComponent(base)}`)
  if (!response.ok) throw new Error('rate request failed')
  const data = (await response.json()) as RateResponse
  if (data.result !== 'success') throw new Error('rate request failed')
  rateCache.set(base, data)
  return data
}

function normalizeCurrency(currency?: string) {
  const value = String(currency || '').trim().toUpperCase()
  if (!value) return ''
  if (['RUR', 'RUB', '₽', 'РУБ', 'РУБ.'].includes(value)) return 'RUB'
  if (['USD', '$'].includes(value)) return 'USD'
  if (['EUR', '€'].includes(value)) return 'EUR'
  if (['KZT', '₸'].includes(value)) return 'KZT'
  if (['BYN', 'BR'].includes(value)) return 'BYN'
  if (['UAH', '₴'].includes(value)) return 'UAH'
  return value
}

function formatMoney(value: number) {
  return value.toLocaleString('ru-RU')
}

function formatSalary(salary?: number, salaryMax?: number, currency = '') {
  const values = [salary, salaryMax].filter((value): value is number => Boolean(value))
  if (values.length === 2) return `${formatMoney(values[0])} - ${formatMoney(values[1])} ${currency}`
  if (salary) return `от ${formatMoney(salary)} ${currency}`
  if (salaryMax) return `до ${formatMoney(salaryMax)} ${currency}`
  return ''
}

function formatRateDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '' : date.toLocaleDateString('ru-RU')
}
</script>

<template>
  <div v-if="hasSalary && sourceCurrency" class="salary-converter" :class="{ 'salary-converter--compact': compact }">
    <label>
      <span>Валюта</span>
      <select v-model="targetCurrency">
        <option v-for="item in visibleTargets" :key="item" :value="item">{{ item }}</option>
      </select>
    </label>
    <div class="salary-converter__result">
      <span v-if="loading">считаем по курсу...</span>
      <span v-else-if="converted">{{ targetCurrency === sourceCurrency ? converted : `~ ${converted}` }}</span>
      <span v-else-if="error">{{ error }}</span>
      <small v-if="rateDate">курс на {{ rateDate }}</small>
    </div>
  </div>
</template>

<style scoped>
.salary-converter {
  align-items: center;
  display: flex;
  flex-wrap: wrap;
  gap: .5rem .75rem;
  margin-top: .55rem;
}

.salary-converter label {
  align-items: center;
  display: inline-flex;
  gap: .4rem;
}

.salary-converter label span,
.salary-converter__result small {
  color: rgb(107 114 128);
  font-size: .72rem;
}

.salary-converter select {
  background: transparent;
  border: 1px solid rgb(209 213 219);
  border-radius: 6px;
  color: inherit;
  font-size: .78rem;
  min-height: 30px;
  padding: .2rem .45rem;
}

.salary-converter__result {
  color: rgb(55 65 81);
  display: flex;
  flex-wrap: wrap;
  font-size: .8rem;
  gap: .35rem;
}

.salary-converter--compact {
  align-items: flex-start;
  flex-direction: column;
}

:global(.dark) .salary-converter select {
  border-color: rgb(55 65 81);
}

:global(.dark) .salary-converter__result {
  color: rgb(209 213 219);
}
</style>
