<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { fetchGetDashboard } from '@/service/api';

defineOptions({ name: 'ManageDashboard' });

const loading = ref(false);
const data = ref<Api.Misc.DashboardData | null>(null);

const cards = computed(() => {
  if (!data.value) return [];
  const d = data.value;

  return [
    { label: '软件总数', value: d.apps.total, sub: `今日 +${d.apps.today}` },
    { label: '用户总数', value: d.users.total, sub: `今日 +${d.users.today}` },
    { label: '总下载量', value: d.downloads, sub: '累计下载' },
    { label: '评论数', value: d.comments, sub: '未删除' },
    { label: '群组数', value: d.groups, sub: '社群' },
    { label: '崩溃上报', value: d.crash_reports, sub: '待查看' },
    { label: '和谐反馈', value: d.harm_reports, sub: '未处理' }
  ];
});

const maxSeries = computed(() => {
  const series = data.value?.series ?? [];
  return Math.max(1, ...series.map(item => Math.max(item.users, item.apps)));
});

async function load() {
  loading.value = true;
  const { data: res, error } = await fetchGetDashboard();
  loading.value = false;

  if (error || !res) {
    window.$message?.error('仪表板加载失败');
    return;
  }

  data.value = res;
}

function dayLabel(date: string) {
  return date.slice(5);
}

onMounted(load);
</script>

<template>
  <div class="p-16px">
    <NSpin :show="loading">
      <div class="mb-16px grid grid-cols-2 gap-12px lg:grid-cols-4">
        <div v-for="card in cards" :key="card.label" class="rounded-12px bg-white p-16px shadow-sm dark:bg-#1f1f23">
          <div class="text-12px op-60">{{ card.label }}</div>
          <div class="mt-6px text-26px font-700">{{ card.value }}</div>
          <div class="mt-2px text-12px op-60">{{ card.sub }}</div>
        </div>
      </div>

      <NCard title="最近 7 天新增" :bordered="false" size="small">
        <div class="flex h-220px items-end gap-8px overflow-x-auto pb-6px">
          <div v-for="item in data?.series ?? []" :key="item.date" class="flex min-w-40px flex-1 flex-col items-center gap-4px">
            <div class="flex h-180px w-full items-end justify-center gap-3px">
              <div
                class="w-5 rounded-t-4px bg-primary"
                :style="{ height: `${Math.max(2, (item.users / maxSeries) * 100)}%` }"
                :title="`用户 +${item.users}`"
              ></div>
              <div
                class="w-5 rounded-t-4px bg-#8b5cf6"
                :style="{ height: `${Math.max(2, (item.apps / maxSeries) * 100)}%` }"
                :title="`软件 +${item.apps}`"
              ></div>
            </div>
            <div class="text-11px op-60">{{ dayLabel(item.date) }}</div>
          </div>
        </div>
        <div class="mt-8px flex items-center gap-16px text-12px">
          <span class="flex items-center gap-6px"><span class="size-8px rounded-full bg-primary"></span>新增用户</span>
          <span class="flex items-center gap-6px"><span class="size-8px rounded-full bg-#8b5cf6"></span>新增软件</span>
        </div>
      </NCard>
    </NSpin>
  </div>
</template>

<style scoped></style>
