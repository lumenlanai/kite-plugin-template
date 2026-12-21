<script setup lang="ts">
// 只读示例：左栏列出笔记，右侧是表格或单条笔记。只调自己清单里声明的两个只读工具。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  applyHostContext, KEmpty, KFailed, KMain, KMainBody, KMainHead, KRail, KRailGroup, KRailHead, KRailItem, KShell, KTable, KTag,
  type KiteApp,
} from '@lumenlanai/kite-app-ui'
import { messages, pickLang, type Lang } from './i18n'

interface NoteSummary { id: string; title: string }
interface Note extends NoteSummary { text: string }

const props = defineProps<{ app: KiteApp }>()

const lang = ref<Lang>(pickLang(document.documentElement.lang))
const t = computed(() => messages[lang.value])
const notes = ref<NoteSummary[]>([])
const selected = ref('all')
const current = ref<Note | null>(null)
const loaded = ref(false)
const failed = ref(false)

const columns = computed(() => [
  { key: 'id', label: t.value.colId, nowrap: true },
  { key: 'title', label: t.value.colTitle },
  { key: 'state', label: t.value.colState, nowrap: true },
])
const heading = computed(() => (selected.value === 'all' ? t.value.all : current.value?.title ?? ''))

async function load() {
  failed.value = false
  try {
    const reply = await props.app.callJSON<{ notes: NoteSummary[] }>('list_notes', {})
    notes.value = reply.notes
  } catch {
    failed.value = true
  } finally {
    loaded.value = true
  }
}

async function select(key: string) {
  selected.value = key
  current.value = null
  if (key === 'all') return
  try {
    current.value = await props.app.callJSON<Note>('get_note', { id: key })
  } catch {
    failed.value = true
  }
}

let stop: (() => void) | undefined
onMounted(async () => {
  // 宿主换主题或语言时，把变量、data-theme、lang 写回根元素，文案跟着换。
  stop = props.app.onHostContext((ctx) => {
    applyHostContext(ctx)
    lang.value = pickLang(ctx.locale)
  })
  const init = await props.app.ready
  applyHostContext(init.hostContext)
  lang.value = pickLang(init.hostContext.locale)
  await load()
})
onBeforeUnmount(() => stop?.())
</script>

<template>
  <KShell>
    <KRail :model-value="selected" :label="t.title" @update:model-value="select">
      <KRailHead :title="t.title" :sub="t.subtitle" />
      <KRailGroup :label="t.group" :count="notes.length" />
      <KRailItem value="all" :count="notes.length">{{ t.all }}</KRailItem>
      <KRailItem v-for="note in notes" :key="note.id" :value="note.id">{{ note.title }}</KRailItem>
    </KRail>
    <KMain>
      <KMainHead :title="heading" />
      <KFailed v-if="failed" :message="t.failed" :retry-label="t.retry" @retry="load" />
      <KMainBody v-else-if="selected !== 'all'">
        <p v-if="current" class="note-text">{{ current.text }}</p>
      </KMainBody>
      <KTable v-else-if="loaded" :columns="columns" :rows="notes" clickable @row-click="(row) => select(row.id)">
        <template #cell-state><KTag tone="ok">{{ t.readable }}</KTag></template>
        <template #empty><KEmpty :title="t.emptyTitle" :text="t.emptyText" /></template>
      </KTable>
    </KMain>
  </KShell>
</template>

<style scoped>
.note-text {
  margin: 0;
  padding: 16px;
  color: var(--k-text);
  font-size: 15px;
  line-height: 1.6;
}
</style>
