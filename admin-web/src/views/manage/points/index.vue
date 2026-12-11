<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NInputNumber, NModal, NPagination, NSelect, NSpace, NTabPane, NTabs, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchAdjustPoints, fetchGetPointsLogs, fetchGetPointsUsers } from '@/service/api';

defineOptions({ name: 'ManagePoints' });

const isMobile = useMediaQuery('(max-width: 767px)');
const tab = ref('users');

const userLoading = ref(false);
const users = ref<Api.Points.UserRow[]>([]);
const userTotal = ref(0);
const userPage = ref(1);
const userPageSize = ref(20);
const userKeyword = ref('');

const showAdjust = ref(false);
const adjustUser = ref<Api.Points.UserRow | null>(null);
const adjustAmount = ref<number | null>(100);
const adjustReason = ref('');
const adjusting = ref(false);

const logLoading = ref(false);
const logs = ref<Api.Points.Log[]>([]);
const logTotal = ref(0);
const logPage = ref(1);
const logPageSize = ref(20);
const logType = ref<Api.Points.Type | ''>('');
const logKeyword = ref('');

const typeOptions = [
  { label: '全部类型', value: '' },
  { label: '签到', value: 'checkin' },
  { label: '邀请', value: 'invite' },
  { label: '任务', value: 'task' },
  { label: '管理员调整', value: 'admin' },
  { label: '兑换', value: 'exchange' },
  { label: '购买', value: 'purchase' }
];

const typeLabel: Record<string, string> = {
  checkin: '签到',
  invite: '邀请',
  task: '任务',
  admin: '管理员调整',
  exchange: '兑换',
  purchase: '购买'
};

const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '520px'));

function userName(row: { nickname?: string | null; username?: string | null; user_id?: number; id?: number }) {
  return row.nickname || row.username || `#${row.user_id ?? row.id ?? 0}`;
}

async function loadUsers() {
  userLoading.value = true;
  const { data, error } = await fetchGetPointsUsers({
    page: userPage.value,
    pageSize: userPageSize.value,
    keyword: userKeyword.value || undefined
  });
  userLoading.value = false;

  if (error || !data) {
    window.$message?.error('积分用户加载失败');
    return;
  }

  users.value = data.items;
  userTotal.value = data.total;
}

function searchUsers() {
  userPage.value = 1;
  loadUsers();
}

function openAdjust(row: Api.Points.UserRow) {
  adjustUser.value = row;
  adjustAmount.value = 100;
  adjustReason.value = '';
  showAdjust.value = true;
}

async function saveAdjust() {
  if (!adjustUser.value || !adjustAmount.value || !adjustReason.value.trim()) {
    window.$message?.error('请填写非 0 积分和原因');
    return;
  }

  adjusting.value = true;
  const { data, error } = await fetchAdjustPoints({
    user_id: adjustUser.value.id,
    amount: adjustAmount.value,
    reason: adjustReason.value.trim()
  });
  adjusting.value = false;

  if (error || !data) {
    window.$message?.error(error?.message || '调整失败');
    return;
  }

  window.$message?.success(`已调整，当前余额 ${data.balance}`);
  showAdjust.value = false;
  loadUsers();
  loadLogs();
}

async function loadLogs() {
  logLoading.value = true;
  const { data, error } = await fetchGetPointsLogs({
    page: logPage.value,
    pageSize: logPageSize.value,
    type: logType.value || undefined,
    keyword: logKeyword.value || undefined
  });
  logLoading.value = false;

  if (error || !data) {
    window.$message?.error('积分日志加载失败');
    return;
  }

  logs.value = data.items;
  logTotal.value = data.total;
}

function searchLogs() {
  logPage.value = 1;
  loadLogs();
}

const userColumns: DataTableColumns<Api.Points.UserRow> = [
  { key: 'user', title: '用户', minWidth: 160, render: row => userName(row) },
  { key: 'id', title: 'ID', width: 80 },
  { key: 'points', title: '余额', width: 100, align: 'right' },
  { key: 'checkin_count', title: '累计签到', width: 100, align: 'right' },
  { key: 'invite_count', title: '已邀请', width: 90, align: 'right' },
  {
    key: 'operate',
    title: '操作',
    width: 100,
    align: 'center',
    render: row => (
      <NButton size="small" type="primary" ghost onClick={() => openAdjust(row)}>
        调分
      </NButton>
    )
  }
];

const logColumns: DataTableColumns<Api.Points.Log> = [
  { key: 'user', title: '用户', minWidth: 140, render: row => userName(row) },
  {
    key: 'type',
    title: '类型',
    width: 110,
    align: 'center',
    render: row => <NTag size="small">{typeLabel[row.type] || row.type}</NTag>
  },
  {
    key: 'amount',
    title: '变动',
    width: 90,
    align: 'right',
    render: row => (row.amount > 0 ? `+${row.amount}` : String(row.amount))
  },
  { key: 'balance_after', title: '余额', width: 90, align: 'right' },
  { key: 'note', title: '备注', minWidth: 160, ellipsis: { tooltip: true } },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) }
];

onMounted(() => {
  loadUsers();
  loadLogs();
});
onActivated(() => {
  loadUsers();
  loadLogs();
});
</script>

<template>
  <div class="p-16px">
    <NCard title="积分管理" :bordered="false" size="small">
      <NTabs v-model:value="tab" type="line" size="small">
        <NTabPane name="users" tab="用户积分">
          <NSpace class="mb-16px" align="center">
            <NInput
              v-model:value="userKeyword"
              placeholder="用户名 / 昵称 / ID"
              clearable
              style="width: 220px"
              @keyup.enter="searchUsers"
              @clear="searchUsers"
            />
            <NButton type="primary" @click="searchUsers">搜索</NButton>
            <NButton @click="loadUsers">刷新</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in users" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <div class="min-w-0">
                  <div class="truncate font-medium">{{ userName(row) }}</div>
                  <div class="mt-2px text-12px op-60">#{{ row.id }} · {{ row.username }}</div>
                </div>
                <div class="text-right">
                  <div class="text-20px font-700">{{ row.points }}</div>
                  <div class="text-11px op-60">积分</div>
                </div>
              </div>
              <div class="mt-6px text-12px op-60">
                累计签到 {{ row.checkin_count }} · 已邀请 {{ row.invite_count }}
              </div>
              <div class="mt-8px flex justify-end">
                <NButton size="tiny" type="primary" ghost @click="openAdjust(row)">调分</NButton>
              </div>
            </div>
            <div v-if="!users.length" class="py-24px text-center op-60">暂无数据</div>
          </div>

          <div class="hidden md:block">
            <NDataTable
              :columns="userColumns"
              :data="users"
              :loading="userLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="userPage"
              v-model:page-size="userPageSize"
              :item-count="userTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${userTotal} 条`"
              @update:page="loadUsers"
              @update:page-size="searchUsers"
            />
          </div>
        </NTabPane>

        <NTabPane name="logs" tab="积分日志">
          <NSpace class="mb-16px" align="center">
            <NSelect v-model:value="logType" :options="typeOptions" style="width: 150px" @update:value="searchLogs" />
            <NInput
              v-model:value="logKeyword"
              placeholder="用户名 / 昵称 / ID / 备注"
              clearable
              style="width: 240px"
              @keyup.enter="searchLogs"
              @clear="searchLogs"
            />
            <NButton type="primary" @click="searchLogs">筛选</NButton>
            <NButton @click="loadLogs">刷新</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in logs" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <span class="truncate font-medium">{{ userName(row) }}</span>
                <span class="flex-shrink-0" :class="row.amount > 0 ? 'text-green' : 'text-red'">
                  {{ row.amount > 0 ? `+${row.amount}` : row.amount }}
                </span>
              </div>
              <div class="mt-4px text-12px op-60">
                {{ typeLabel[row.type] || row.type }} · 余额 {{ row.balance_after }} ·
                {{ row.created_at.slice(0, 16) }}
              </div>
              <div v-if="row.note" class="mt-2px break-all text-12px">{{ row.note }}</div>
            </div>
            <div v-if="!logs.length" class="py-24px text-center op-60">暂无数据</div>
          </div>

          <div class="hidden md:block">
            <NDataTable
              :columns="logColumns"
              :data="logs"
              :loading="logLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="logPage"
              v-model:page-size="logPageSize"
              :item-count="logTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${logTotal} 条`"
              @update:page="loadLogs"
              @update:page-size="searchLogs"
            />
          </div>
        </NTabPane>
      </NTabs>
    </NCard>

    <NModal v-model:show="showAdjust" preset="card" title="调整积分" :style="{ width: modalWidth }">
      <NForm label-placement="top">
        <NFormItem :label="adjustUser ? `${userName(adjustUser)}（当前 ${adjustUser.points} 分）` : '用户'">
          <NInputNumber v-model:value="adjustAmount" :min="-1000000" :max="1000000" class="w-full" />
        </NFormItem>
        <NFormItem label="原因" required>
          <NInput v-model:value="adjustReason" maxlength="100" placeholder="写清为什么加减分" />
        </NFormItem>
        <div class="text-12px op-60">正数加分，负数扣分；扣到负数会被拒绝。</div>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showAdjust = false">取消</NButton>
          <NButton type="primary" :loading="adjusting" @click="saveAdjust">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
