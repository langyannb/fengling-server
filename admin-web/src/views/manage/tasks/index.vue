<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import {
  NButton,
  NDataTable,
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NModal,
  NSelect,
  NSpace,
  NSwitch,
  NTag
} from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteTask, fetchGetTasks, fetchSaveTask } from '@/service/api';

defineOptions({ name: 'ManageTasks' });

const isMobile = useMediaQuery('(max-width: 767px)');
const loading = ref(false);
const tasks = ref<Api.Task.Item[]>([]);

const showForm = ref(false);
const saving = ref(false);
const editingId = ref<number | null>(null);
const form = ref<Api.Task.Payload>({
  key: '',
  name: '',
  description: '',
  points: 10,
  daily_limit: 1,
  condition_type: 'manual',
  condition_value: 0,
  enabled: true,
  sort_order: 0
});

const conditionOptions = [
  { label: '签到', value: 'checkin' },
  { label: '邀请数', value: 'invite' },
  { label: '评论数', value: 'comment' },
  { label: '手动/无条件', value: 'manual' }
];

const conditionLabel: Record<string, string> = {
  checkin: '签到',
  invite: '邀请数',
  comment: '评论数',
  manual: '手动'
};

const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '560px'));

async function load() {
  loading.value = true;
  const { data, error } = await fetchGetTasks();
  loading.value = false;

  if (error || !data) {
    window.$message?.error('任务加载失败');
    return;
  }

  tasks.value = data;
}

function openForm(row?: Api.Task.Item) {
  editingId.value = row?.id ?? null;
  form.value = row
    ? {
        key: row.key,
        name: row.name,
        description: row.description,
        points: row.points,
        daily_limit: row.daily_limit,
        condition_type: row.condition_type,
        condition_value: row.condition_value,
        enabled: row.enabled,
        sort_order: row.sort_order
      }
    : {
        key: '',
        name: '',
        description: '',
        points: 10,
        daily_limit: 1,
        condition_type: 'manual',
        condition_value: 0,
        enabled: true,
        sort_order: 0
      };
  showForm.value = true;
}

async function save() {
  if (!form.value.name.trim()) {
    window.$message?.error('任务名称不能为空');
    return;
  }
  if (!editingId.value && !/^[a-z0-9_]{2,40}$/.test(form.value.key || '')) {
    window.$message?.error('key 只能用小写字母/数字/下划线，2-40 位');
    return;
  }

  saving.value = true;
  const { error } = await fetchSaveTask(editingId.value, { ...form.value });
  saving.value = false;

  if (error) {
    window.$message?.error(error?.message || '保存失败');
    return;
  }

  window.$message?.success('已保存');
  showForm.value = false;
  load();
}

function remove(row: Api.Task.Item) {
  window.$dialog?.warning({
    title: '删除任务',
    content: `确定删除任务「${row.name}」吗？历史领取记录保留，但用户不再看到该任务。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeleteTask(row.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      load();
    }
  });
}

const columns: DataTableColumns<Api.Task.Item> = [
  { key: 'name', title: '任务', minWidth: 150 },
  { key: 'key', title: 'key', width: 110 },
  {
    key: 'condition',
    title: '条件',
    width: 110,
    render: row => `${conditionLabel[row.condition_type] || row.condition_type}${row.condition_value ? ` ${row.condition_value}` : ''}`
  },
  { key: 'points', title: '积分', width: 80, align: 'right' },
  { key: 'daily_limit', title: '每日上限', width: 90, align: 'right', render: row => (row.daily_limit ? row.daily_limit : '仅一次') },
  {
    key: 'enabled',
    title: '启用',
    width: 80,
    align: 'center',
    render: row => (
      <NTag type={row.enabled ? 'success' : 'warning'} size="small">
        {row.enabled ? '启用' : '停用'}
      </NTag>
    )
  },
  {
    key: 'operate',
    title: '操作',
    width: 140,
    align: 'center',
    render: row => (
      <NSpace justify="center" size="small">
        <NButton size="small" onClick={() => openForm(row)}>
          编辑
        </NButton>
        <NButton size="small" type="error" ghost onClick={() => remove(row)}>
          删除
        </NButton>
      </NSpace>
    )
  }
];

onMounted(load);
onActivated(load);
</script>

<template>
  <div class="p-16px">
    <NCard title="任务配置" :bordered="false" size="small">
      <div class="mb-12px flex items-center justify-between gap-8px">
        <span class="text-13px op-60">每日上限 0 = 仅可领取一次；条件按真实数据判断。</span>
        <NButton type="primary" size="small" @click="openForm()">新增任务</NButton>
      </div>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in tasks" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0">
              <div class="truncate font-medium">{{ row.name }}</div>
              <div class="mt-2px text-12px op-60">
                {{ row.key }} · {{ conditionLabel[row.condition_type] }} {{ row.condition_value }} · +{{ row.points }}
              </div>
              <div class="mt-2px text-12px op-60">
                每日 {{ row.daily_limit || '仅一次' }} · 排序 {{ row.sort_order }}
              </div>
            </div>
            <NTag :type="row.enabled ? 'success' : 'warning'" size="tiny">
              {{ row.enabled ? '启用' : '停用' }}
            </NTag>
          </div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="openForm(row)">编辑</NButton>
            <NButton size="tiny" type="error" ghost @click="remove(row)">删除</NButton>
          </div>
        </div>
        <div v-if="!tasks.length" class="py-24px text-center op-60">暂无任务</div>
      </div>

      <div class="hidden md:block">
        <NDataTable
          :columns="columns"
          :data="tasks"
          :loading="loading"
          :row-key="row => row.id"
          :bordered="false"
          size="small"
        />
      </div>
    </NCard>

    <NModal
      v-model:show="showForm"
      preset="card"
      :title="editingId ? '编辑任务' : '新增任务'"
      :style="{ width: modalWidth }"
    >
      <NForm label-placement="top">
        <NFormItem label="key" :required="!editingId">
          <NInput v-model:value="form.key" :disabled="!!editingId" maxlength="40" placeholder="如 daily_share" />
        </NFormItem>
        <NFormItem label="名称" required>
          <NInput v-model:value="form.name" maxlength="60" />
        </NFormItem>
        <NFormItem label="描述">
          <NInput v-model:value="form.description" type="textarea" :rows="2" maxlength="255" />
        </NFormItem>
        <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
          <NGridItem>
            <NFormItem label="奖励积分">
              <NInputNumber v-model:value="form.points" :min="0" :max="1000000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="每日上限（0=仅一次）">
              <NInputNumber v-model:value="form.daily_limit" :min="0" :max="999" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="条件类型">
              <NSelect v-model:value="form.condition_type" :options="conditionOptions" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="条件数量">
              <NInputNumber v-model:value="form.condition_value" :min="0" :max="1000000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="form.sort_order" :min="-99999" :max="99999" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="启用">
              <NSwitch v-model:value="form.enabled" />
            </NFormItem>
          </NGridItem>
        </NGrid>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showForm = false">取消</NButton>
          <NButton type="primary" :loading="saving" @click="save">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
