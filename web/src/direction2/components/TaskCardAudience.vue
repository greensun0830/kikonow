<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import { NButton, NSelect } from 'naive-ui';
import { taskApi, type CardFollower, type TaskCardState } from '../api/tasks';
import { formatDateTime, t } from '../i18n';

const props = defineProps<{ workspace: string; taskId: string; card: TaskCardState; handler: string }>();
const emit = defineEmits<{ changed: [] }>();
const choices = ref<CardFollower[]>([]);
const loading = ref(false);
const busy = ref(false);
const error = ref('');
let search: AbortController | undefined;
onBeforeUnmount(() => search?.abort());

function label(person: CardFollower) {
  const kind = person.kind.endsWith('group') ? t('tasks.audience.group') : t('tasks.audience.person');
  return kind + ' · ' + (person.name || person.id.slice(0, 8));
}
const options = computed(() => choices.value.map(item => ({ label: label(item), value: item.kind + item.id })));

async function candidates(q: string) {
  search?.abort();
  search = new AbortController();
  const { signal } = search;
  loading.value = true;
  error.value = '';
  choices.value = [];
  try {
    const page = await taskApi.followerCandidates(props.workspace, props.taskId, q, signal);
    if (!signal.aborted) choices.value = page.items;
  } catch (e) {
    if (!signal.aborted) error.value = e instanceof Error ? e.message : t('tasks.audience.error');
  } finally {
    if (!signal.aborted) loading.value = false;
  }
}
async function change(item: CardFollower, remove: boolean) {
  if (busy.value || !props.card.can_manage) return;
  busy.value = true;
  error.value = '';
  try {
    await taskApi.changeFollower(props.workspace, props.taskId, props.card.version, item, remove);
    choices.value = [];
    emit('changed');
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('tasks.audience.error');
  } finally {
    busy.value = false;
  }
}
function add(key: string) {
  const item = choices.value.find(candidate => candidate.kind + candidate.id === key);
  if (item) void change(item, false);
}
</script>

<template>
  <div class="audience">
    <div class="people">
      <span>{{ t('tasks.audience.handler') }} <b>{{ handler }}</b></span>
      <span v-if="card.creator">{{ t('tasks.audience.creator') }} <b>{{ card.creator }}</b></span>
      <span v-if="card.confirmer">{{ t('tasks.audience.confirmer') }} <b>{{ card.confirmer }}</b></span>
      <span v-if="card.shared_only">{{ t('tasks.audience.readOnly') }}</span>
    </div>
    <details v-if="card.can_manage">
      <summary>{{ t('tasks.audience.followers') }} · {{ card.followers?.length || 0 }}</summary>
      <p>{{ t('tasks.audience.notice') }}</p>
      <div v-for="item in card.followers" :key="item.kind + item.id" class="person">
        <span>{{ label(item) }}</span>
        <NButton quaternary size="tiny" :disabled="busy" :aria-label="t('tasks.audience.remove') + ' ' + label(item)"
          @click="change(item, true)">{{ t('tasks.audience.remove') }}</NButton>
      </div>
      <p v-if="!card.followers?.length">{{ t('tasks.audience.empty') }}</p>
      <NSelect size="small" filterable remote :value="null" :options="options" :loading="loading" :disabled="busy"
        :aria-label="t('tasks.audience.add')" :placeholder="t('tasks.audience.search')"
        @focus="candidates('')" @search="candidates" @update:value="add" />
      <p v-if="error" role="alert">{{ error }}</p>
    </details>
    <details v-if="card.timeline?.length">
      <summary>{{ t('tasks.audience.timeline') }}</summary>
      <ol>
        <li v-for="(entry, index) in card.timeline" :key="index">
          <time v-if="entry.at" :datetime="entry.at">{{ formatDateTime(entry.at) }}</time>
          <span v-else-if="entry.edition">{{ t('tasks.card.edition', { edition: entry.edition }) }} · </span>
          <b>{{ t(`tasks.event.${entry.kind}`) }}</b> {{ entry.text }}
        </li>
      </ol>
    </details>
  </div>
</template>

<style scoped>
.audience { display: grid; gap: 8px; font-size: 12px; color: var(--id-text-secondary); overflow-wrap: anywhere; }
.people, .person { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 16px; }
.person { justify-content: space-between; margin: 6px 0; }
b { font-weight: 500; color: var(--id-text-primary); }
summary { cursor: pointer; }
ol { list-style: none; margin: 8px 0 0; padding: 0; max-height: 230px; overflow: auto; }
li { padding: 4px 0; white-space: pre-wrap; }
time { font-variant-numeric: tabular-nums; margin-inline-end: 8px; }
[role=alert] { color: var(--id-danger); }
</style>
