<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import {
  NButton,
  NCheckbox,
  NDataTable,
  NForm,
  NFormItem,
  NGrid,
  NGridItem,
  NInput,
  NInputNumber,
  NModal,
  NPagination,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTabPane,
  NTabs,
  NTag
} from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import {
  fetchBatchDeleteLotteryCodes,
  fetchClearLotteryCodes,
  fetchDeleteLotteryCode,
  fetchDeleteLotteryPrize,
  fetchGetLotteryConfig,
  fetchGetLotteryCodes,
  fetchGetLotteryDraws,
  fetchGetLotteryUsers,
  fetchGetPrizes,
  fetchImportLotteryCodes,
  fetchResetAllLotteryQuota,
  fetchResetLotteryUserQuota,
  fetchSaveLotteryPrize,
  fetchSetAllLotteryQuota,
  fetchSetLotteryUserQuota,
  fetchUpdateLotteryConfig
} from '@/service/api';

defineOptions({ name: 'ManageLottery' });

const isMobile = useMediaQuery('(max-width: 767px)');

const tab = ref('config');

const configLoading = ref(false);
const configSaving = ref(false);
const config = ref<Api.Social.LotteryConfig>({
  enabled: false,
  title: '',
  content: '',
  per_user_limit: 0,
  daily_limit: 0,
  week_limit: 0,
  cooldown_seconds: 0,
  success_text: '',
  empty_text: '',
  show_stock: false
});

async function loadConfig() {
  configLoading.value = true;
  const { data, error } = await fetchGetLotteryConfig();

  if (!error && data) config.value = data;
  else window.$message?.error('活动配置加载失败');

  configLoading.value = false;
}

async function saveConfig() {
  if (!config.value.title.trim()) {
    window.$message?.error('标题不能为空');
    return;
  }

  configSaving.value = true;
  const { data, error } = await fetchUpdateLotteryConfig({ ...config.value });
  configSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  if (data) config.value = data;
  window.$message?.success('保存成功');
}

/* ================= 奖品 ================= */
const prizes = ref<Api.Social.Prize[]>([]);

const prizeModal = ref(false);
const prizeSaving = ref(false);
const prizeEditingId = ref<number | null>(null);
const prizeForm = ref<Api.Social.PrizePayload>({
  name: '',
  card_type: '通用',
  description: '',
  weight: 100,
  sort_order: 0,
  is_active: true
});

const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '620px'));

function openPrize(row?: Api.Social.Prize) {
  prizeEditingId.value = row?.id ?? null;
  prizeForm.value = row
    ? {
        name: row.name,
        card_type: row.card_type,
        description: row.description,
        weight: row.weight,
        sort_order: row.sort_order,
        is_active: row.is_active
      }
    : { name: '', card_type: '通用', description: '', weight: 100, sort_order: 0, is_active: true };
  prizeModal.value = true;
}

async function savePrize() {
  if (!prizeForm.value.name.trim()) {
    window.$message?.error('奖品名称不能为空');
    return;
  }

  prizeSaving.value = true;
  const { data, error } = await fetchSaveLotteryPrize(prizeEditingId.value, { ...prizeForm.value });
  prizeSaving.value = false;

  if (error || !data) {
    window.$message?.error(error?.message || '保存失败');
    return;
  }

  window.$message?.success(prizeEditingId.value ? '已保存' : '已新增');
  prizeModal.value = false;
  loadPrizes();
}

function deletePrize(row: Api.Social.Prize) {
  if (row.draw_count > 0) {
    window.$message?.error('该奖品已有中奖记录，不能删除');
    return;
  }

  window.$dialog?.warning({
    title: '删除奖品',
    content: `确定删除「${row.name}」？将同时删除该奖品下 ${row.code_total} 条卡密（未使用 ${row.left} 条，已发放 ${row.code_used} 条），此操作不可撤销。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchDeleteLotteryPrize(row.id);

      if (error || !data) {
        window.$message?.error(error?.message || '删除失败');
        return;
      }

      window.$message?.success(`已删除奖品及 ${data.deleted_codes} 条卡密`);
      loadPrizes();
      loadCodes();
    }
  });
}

/* ================= 卡密 ================= */
const codeLoading = ref(false);
const codes = ref<Api.Social.Code[]>([]);
const codeTotal = ref(0);
const codePage = ref(1);
const codeSize = ref(20);
const codePrize = ref<number | null>(null);
const codeUsed = ref<number | ''>('');
const codeKeyword = ref('');
const checkedCodeIds = ref<number[]>([]);

const showImport = ref(false);
const importPrize = ref<number | null>(null);
const importText = ref('');
const importing = ref(false);

const prizeOptions = computed(() => prizes.value.map(item => ({ label: item.name, value: item.id })));

const usedOptions = [
  { label: '全部状态', value: '' },
  { label: '未使用', value: 0 },
  { label: '已使用', value: 1 }
];

async function loadPrizes() {
  const { data, error } = await fetchGetPrizes();
  if (!error && data) prizes.value = data;
  else window.$message?.error('奖品加载失败');
}

async function loadCodes() {
  codeLoading.value = true;

  const { data, error } = await fetchGetLotteryCodes({
    page: codePage.value,
    pageSize: codeSize.value,
    prize_id: codePrize.value,
    used: codeUsed.value === '' ? null : codeUsed.value,
    keyword: codeKeyword.value || undefined
  });

  if (!error && data) {
    codes.value = data.items;
    codeTotal.value = data.total;
  } else {
    window.$message?.error('卡密加载失败');
  }

  codeLoading.value = false;
}

function handleCodeSearch() {
  codePage.value = 1;
  loadCodes();
}

function handleDeleteCode(row: Api.Social.Code) {
  window.$dialog?.warning({
    title: '删除卡密',
    content: `确定删除卡密「${row.code}」吗？${row.user_id ? '该卡密已被领取，删除后中奖记录仍保留。' : '此操作不可撤销。'}`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteLotteryCode(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      loadCodes();
      loadPrizes();
    }
  });
}

function toggleCode(id: number, checked: boolean) {
  if (checked) {
    if (!checkedCodeIds.value.includes(id)) checkedCodeIds.value.push(id);
  } else {
    checkedCodeIds.value = checkedCodeIds.value.filter(item => item !== id);
  }
}

function setCheckedCodes(keys: Array<string | number>) {
  checkedCodeIds.value = keys.map(Number);
}

function selectAllCodes() {
  checkedCodeIds.value = codes.value.map(row => row.id);
}

function invertCodes() {
  checkedCodeIds.value = codes.value.filter(row => !checkedCodeIds.value.includes(row.id)).map(row => row.id);
}

function clearAllCodes() {
  const totalCodes = prizes.value.reduce((sum, prize) => sum + prize.code_total, 0);

  window.$dialog?.warning({
    title: '清空全部卡密',
    content: `将删除全部 ${totalCodes} 条卡密（包括已发放的）。中奖记录会保留，但对应卡密将失效，此操作不可撤销。`,
    positiveText: '全部删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchClearLotteryCodes(null, true);

      if (error || !data) {
        window.$message?.error('清空失败');
        return;
      }

      window.$message?.success(`已删除 ${data.deleted} 条卡密`);
      checkedCodeIds.value = [];
      loadCodes();
      loadPrizes();
    }
  });
}

function handleBatchDeleteCodes() {
  if (!checkedCodeIds.value.length) return;

  const ids = [...checkedCodeIds.value];

  window.$dialog?.warning({
    title: '批量删除卡密',
    content: `确定删除选中的 ${ids.length} 条卡密吗？已发放的卡密会被跳过，此操作不可撤销。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchBatchDeleteLotteryCodes(ids);

      if (error || !data) {
        window.$message?.error('批量删除失败');
        return;
      }

      window.$message?.success(`已删除 ${data.deleted} 条，跳过 ${data.skipped} 条`);
      checkedCodeIds.value = [];
      loadCodes();
      loadPrizes();
    }
  });
}

function openImport() {
  importPrize.value = codePrize.value;
  importText.value = '';
  showImport.value = true;
}

async function handleImport() {
  if (!importPrize.value) {
    window.$message?.error('请选择奖品');
    return;
  }

  if (!importText.value.trim()) {
    window.$message?.error('请粘贴卡密');
    return;
  }

  importing.value = true;
  const { data, error } = await fetchImportLotteryCodes(importPrize.value, importText.value);
  importing.value = false;

  if (error || !data) {
    window.$message?.error('导入失败');
    return;
  }

  const invalid = data.invalid ? `，无效 ${data.invalid} 条` : '';
  window.$message?.success(`导入 ${data.inserted} 条，重复 ${data.duplicated} 条${invalid}`);
  showImport.value = false;
  loadCodes();
  loadPrizes();
}

/* ================= 用户次数 ================= */
const userLoading = ref(false);
const lotteryUsers = ref<Api.Social.LotteryUser[]>([]);
const userTotal = ref(0);
const userPage = ref(1);
const userSize = ref(20);
const userKeyword = ref('');

const quotaModal = ref(false);
const quotaUser = ref<Api.Social.LotteryUser | null>(null);
const quotaValue = ref(-1);
const quotaSaving = ref(false);
const allQuota = ref(-1);
const allQuotaSaving = ref(false);
const resetAllSaving = ref(false);

function userName(row: Api.Social.LotteryUser) {
  return row.nickname || row.username || `#${row.id}`;
}

function quotaText(quota: number) {
  return quota < 0 ? '跟随默认' : String(quota);
}

async function loadUsers() {
  userLoading.value = true;

  const { data, error } = await fetchGetLotteryUsers({
    page: userPage.value,
    pageSize: userSize.value,
    keyword: userKeyword.value || undefined
  });

  if (!error && data) {
    lotteryUsers.value = data.items;
    userTotal.value = data.total;
  } else {
    window.$message?.error('用户加载失败');
  }

  userLoading.value = false;
}

function handleUserSearch() {
  userPage.value = 1;
  loadUsers();
}

function openQuota(row: Api.Social.LotteryUser) {
  quotaUser.value = row;
  quotaValue.value = row.lottery_quota;
  quotaModal.value = true;
}

async function saveQuota() {
  if (!quotaUser.value) return;

  quotaSaving.value = true;
  const { data, error } = await fetchSetLotteryUserQuota(quotaUser.value.id, quotaValue.value);
  quotaSaving.value = false;

  if (error || !data) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('已保存');
  quotaModal.value = false;
  loadUsers();
}

function resetUserQuota(row: Api.Social.LotteryUser) {
  window.$dialog?.warning({
    title: '重置抽奖次数',
    content: `将清零「${userName(row)}」的已抽次数（中奖记录保留），quota 仍为 ${quotaText(row.lottery_quota)}。`,
    positiveText: '重置',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchResetLotteryUserQuota(row.id);

      if (error || !data) {
        window.$message?.error('重置失败');
        return;
      }

      window.$message?.success('已重置');
      loadUsers();
    }
  });
}

function saveAllQuota() {
  window.$dialog?.warning({
    title: '批量设置全员次数',
    content: `将把所有用户的 lottery_quota 设为 ${quotaText(allQuota.value)}（-1 表示跟随活动默认）。`,
    positiveText: '设置',
    negativeText: '取消',
    onPositiveClick: async () => {
      allQuotaSaving.value = true;
      const { data, error } = await fetchSetAllLotteryQuota(allQuota.value);
      allQuotaSaving.value = false;

      if (error || !data) {
        window.$message?.error('设置失败');
        return;
      }

      window.$message?.success(`已更新 ${data.updated} 个用户`);
      loadUsers();
    }
  });
}

function resetAllQuota() {
  window.$dialog?.warning({
    title: '重置全员次数',
    content: '将清零所有用户的已抽次数与今日次数（中奖记录保留），此操作不可撤销。',
    positiveText: '重置',
    negativeText: '取消',
    onPositiveClick: async () => {
      resetAllSaving.value = true;
      const { data, error } = await fetchResetAllLotteryQuota();
      resetAllSaving.value = false;

      if (error || !data) {
        window.$message?.error('重置失败');
        return;
      }

      window.$message?.success(`已重置 ${data.updated} 个用户`);
      loadUsers();
    }
  });
}

/* ================= 中奖记录 ================= */
const drawLoading = ref(false);
const draws = ref<Api.Social.Draw[]>([]);
const drawTotal = ref(0);
const drawPage = ref(1);
const drawSize = ref(20);
const drawPrize = ref<number | null>(null);
const drawKeyword = ref('');

async function loadDraws() {
  drawLoading.value = true;

  const { data, error } = await fetchGetLotteryDraws({
    page: drawPage.value,
    pageSize: drawSize.value,
    prize_id: drawPrize.value,
    keyword: drawKeyword.value || undefined
  });

  if (!error && data) {
    draws.value = data.items;
    drawTotal.value = data.total;
  } else {
    window.$message?.error('中奖记录加载失败');
  }

  drawLoading.value = false;
}

function handleDrawSearch() {
  drawPage.value = 1;
  loadDraws();
}

/* ================= 表格列 ================= */
const prizeColumns: DataTableColumns<Api.Social.Prize> = [
  { key: 'name', title: '奖品', minWidth: 140 },
  { key: 'card_type', title: '类型', width: 100 },
  { key: 'weight', title: '权重', width: 80, align: 'right' },
  { key: 'sort_order', title: '排序', width: 80, align: 'right' },
  {
    key: 'stock',
    title: '库存',
    width: 130,
    align: 'right',
    render: row => `${row.left} / ${row.code_total}`
  },
  {
    key: 'is_active',
    title: '启用',
    width: 80,
    align: 'center',
    render: row => (
      <NTag type={row.is_active ? 'success' : 'warning'} size="small">
        {row.is_active ? '启用' : '停用'}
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
        <NButton size="small" onClick={() => openPrize(row)}>
          编辑
        </NButton>
        <NButton size="small" type="error" ghost onClick={() => deletePrize(row)}>
          删除
        </NButton>
      </NSpace>
    )
  }
];

const codeColumns: DataTableColumns<Api.Social.Code> = [
  { type: 'selection' },
  { key: 'code', title: '卡密', minWidth: 220, ellipsis: { tooltip: true } },
  { key: 'prize_name', title: '奖品', width: 120 },
  {
    key: 'state',
    title: '状态',
    width: 110,
    align: 'center',
    render: row => (
      <NTag type={row.user_id ? 'warning' : 'success'} size="small">
        {row.user_id ? '已领取' : '未使用'}
      </NTag>
    )
  },
  { key: 'created_at', title: '导入时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="error" ghost size="small" onClick={() => handleDeleteCode(row)}>
        删除
      </NButton>
    )
  }
];

const userColumns: DataTableColumns<Api.Social.LotteryUser> = [
  { key: 'user', title: '用户', minWidth: 160, render: row => userName(row) },
  { key: 'id', title: 'ID', width: 80 },
  { key: 'lottery_quota', title: 'quota', width: 100, align: 'right', render: row => quotaText(row.lottery_quota) },
  { key: 'drawn', title: '已抽', width: 90, align: 'right' },
  { key: 'left', title: '剩余', width: 90, align: 'right' },
  {
    key: 'operate',
    title: '操作',
    width: 150,
    align: 'center',
    render: row => (
      <NSpace justify="center" size="small">
        <NButton size="small" onClick={() => openQuota(row)}>
          改次数
        </NButton>
        <NButton size="small" type="warning" ghost onClick={() => resetUserQuota(row)}>
          重置
        </NButton>
      </NSpace>
    )
  }
];

const drawColumns: DataTableColumns<Api.Social.Draw> = [
  { key: 'user', title: '用户', width: 140, render: row => row.nickname || row.username || `#${row.user_id}` },
  { key: 'prize_name', title: '奖品', width: 130 },
  { key: 'code', title: '卡密', minWidth: 220, ellipsis: { tooltip: true } },
  { key: 'created_at', title: '中奖时间', width: 160, render: row => row.created_at.slice(0, 16) }
];

onMounted(() => {
  loadConfig();
  loadPrizes();
  loadCodes();
  loadUsers();
  loadDraws();
});
</script>

<template>
  <div class="p-16px">
    <NCard title="抽奖管理" :bordered="false" size="small">
      <NTabs v-model:value="tab" type="line" size="small">
        <NTabPane name="config" tab="配置">
          <NSpin :show="configLoading">
            <NForm label-placement="top" class="max-w-760px">
              <NSpace align="center" class="mb-12px">
                <span>启用抽奖</span>
                <NSwitch v-model:value="config.enabled" />
              </NSpace>

              <NSpace align="center" class="mb-12px">
                <span>客户端显示剩余份数</span>
                <NSwitch v-model:value="config.show_stock" />
                <span class="text-12px op-60">关闭后客户端不显示各奖品剩余份数（后台仍显示库存）</span>
              </NSpace>

              <NFormItem label="标题" required>
                <NInput v-model:value="config.title" maxlength="50" placeholder="活动标题" />
              </NFormItem>

              <NFormItem label="说明">
                <NInput v-model:value="config.content" type="textarea" :rows="4" maxlength="2000" placeholder="活动说明" />
              </NFormItem>

              <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
                <NGridItem>
                  <NFormItem label="每人上限">
                    <NInputNumber v-model:value="config.per_user_limit" :min="0" :max="9999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每日次数">
                    <NInputNumber v-model:value="config.daily_limit" :min="0" :max="999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每周次数">
                    <NInputNumber v-model:value="config.week_limit" :min="0" :max="999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="冷却（秒）">
                    <NInputNumber v-model:value="config.cooldown_seconds" :min="0" :max="86400" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="成功文案">
                    <NInput v-model:value="config.success_text" maxlength="200" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="抽空文案">
                    <NInput v-model:value="config.empty_text" maxlength="200" />
                  </NFormItem>
                </NGridItem>
              </NGrid>

              <NSpace>
                <NButton type="primary" :loading="configSaving" @click="saveConfig">保存配置</NButton>
                <NButton :disabled="configLoading" @click="loadConfig">刷新</NButton>
              </NSpace>
            </NForm>
          </NSpin>
        </NTabPane>

        <NTabPane name="prizes" tab="奖品">
          <div class="mb-12px flex items-center justify-between gap-8px">
            <span class="text-13px op-60">库存 = 未使用卡密数；删除奖品不会动中奖记录</span>
            <NButton type="primary" size="small" @click="openPrize()">新增奖品</NButton>
          </div>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in prizes" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <span class="truncate font-medium">{{ row.name }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '启用' : '停用' }}
                </NTag>
              </div>
              <div class="mt-4px text-12px op-60">
                {{ row.card_type }} · 权重 {{ row.weight }} · 排序 {{ row.sort_order }} · 库存 {{ row.left }}/{{ row.code_total }}
              </div>
              <div class="mt-8px flex justify-end gap-8px">
                <NButton size="tiny" @click="openPrize(row)">编辑</NButton>
                <NButton size="tiny" type="error" ghost @click="deletePrize(row)">删除</NButton>
              </div>
            </div>
            <div v-if="!prizes.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="prizeColumns"
              :data="prizes"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>
        </NTabPane>

        <NTabPane name="codes" tab="卡密">
          <div class="mb-12px flex flex-wrap gap-6px">
            <NTag v-for="p in prizes" :key="p.id" size="small" :bordered="false">
              {{ p.name }}：总 {{ p.code_total }} · 未用 {{ p.left }} · 已发 {{ p.code_used }}
            </NTag>
          </div>

          <NSpace class="mb-16px" align="center">
            <NInput
              v-model:value="codeKeyword"
              placeholder="搜索卡密"
              clearable
              style="width: 200px"
              @keyup.enter="handleCodeSearch"
              @clear="handleCodeSearch"
            />
            <NSelect
              v-model:value="codePrize"
              :options="prizeOptions"
              placeholder="全部奖品"
              clearable
              style="width: 150px"
              @update:value="handleCodeSearch"
            />
            <NSelect v-model:value="codeUsed" :options="usedOptions" style="width: 130px" @update:value="handleCodeSearch" />
            <NButton type="primary" @click="handleCodeSearch">搜索</NButton>
            <NButton @click="openImport">按奖品导入</NButton>
            <NButton size="small" @click="selectAllCodes">全选本页</NButton>
            <NButton size="small" :disabled="!codes.length" @click="invertCodes">反选</NButton>
            <NButton type="error" ghost :disabled="!checkedCodeIds.length" @click="handleBatchDeleteCodes">
              批量删除{{ checkedCodeIds.length ? `（${checkedCodeIds.length}）` : '' }}
            </NButton>
            <NButton type="error" @click="clearAllCodes">清空全部</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in codes" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <NCheckbox
                  class="flex-shrink-0"
                  :checked="checkedCodeIds.includes(row.id)"
                  @update:checked="value => toggleCode(row.id, value)"
                />
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-12px">{{ row.code }}</div>
                  <div class="mt-4px text-12px op-60">
                    {{ row.prize_name }} · {{ row.user_id ? '已领取' : '未使用' }} · {{ row.created_at.slice(0, 10) }}
                  </div>
                </div>
                <NButton size="tiny" type="error" ghost class="flex-shrink-0" @click="handleDeleteCode(row)">
                  删除
                </NButton>
              </div>
            </div>
            <div v-if="!codes.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="codeColumns"
              :data="codes"
              :loading="codeLoading"
              :row-key="row => row.id"
              :checked-row-keys="checkedCodeIds"
              :bordered="false"
              size="small"
              @update:checked-row-keys="setCheckedCodes"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="codePage"
              v-model:page-size="codeSize"
              :item-count="codeTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${codeTotal} 条`"
              @update:page="loadCodes"
              @update:page-size="handleCodeSearch"
            />
          </div>
        </NTabPane>

        <NTabPane name="users" tab="用户次数">
          <NSpace class="mb-16px" align="center">
            <NInput
              v-model:value="userKeyword"
              placeholder="用户名 / 昵称 / ID"
              clearable
              style="width: 220px"
              @keyup.enter="handleUserSearch"
              @clear="handleUserSearch"
            />
            <NButton type="primary" @click="handleUserSearch">搜索</NButton>
            <NButton @click="loadUsers">刷新</NButton>
          </NSpace>

          <div class="mb-16px flex flex-wrap items-center gap-8px rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
            <span class="text-13px op-70">全员 quota</span>
            <NInputNumber v-model:value="allQuota" :min="-1" :max="9999" style="width: 120px" />
            <NButton size="small" type="primary" ghost :loading="allQuotaSaving" @click="saveAllQuota">批量设置</NButton>
            <NButton size="small" type="warning" ghost :loading="resetAllSaving" @click="resetAllQuota">重置全员次数</NButton>
          </div>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in lotteryUsers" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <div class="min-w-0">
                  <div class="truncate font-medium">{{ userName(row) }}</div>
                  <div class="mt-2px text-12px op-60">#{{ row.id }} · {{ row.username }}</div>
                </div>
                <div class="flex-shrink-0 text-right text-12px">
                  <div>quota {{ quotaText(row.lottery_quota) }}</div>
                  <div class="op-60">已抽 {{ row.drawn }} · 剩余 {{ row.left }}</div>
                </div>
              </div>
              <div class="mt-8px flex justify-end gap-8px">
                <NButton size="tiny" @click="openQuota(row)">改次数</NButton>
                <NButton size="tiny" type="warning" ghost @click="resetUserQuota(row)">重置</NButton>
              </div>
            </div>
            <div v-if="!lotteryUsers.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="userColumns"
              :data="lotteryUsers"
              :loading="userLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="userPage"
              v-model:page-size="userSize"
              :item-count="userTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${userTotal} 条`"
              @update:page="loadUsers"
              @update:page-size="handleUserSearch"
            />
          </div>
        </NTabPane>

        <NTabPane name="draws" tab="中奖">
          <NSpace class="mb-16px" align="center">
            <NSelect
              v-model:value="drawPrize"
              :options="prizeOptions"
              placeholder="全部奖品"
              clearable
              style="width: 160px"
              @update:value="handleDrawSearch"
            />
            <NInput
              v-model:value="drawKeyword"
              placeholder="卡密 / 用户名 / 昵称 / ID"
              clearable
              style="width: 220px"
              @keyup.enter="handleDrawSearch"
              @clear="handleDrawSearch"
            />
            <NButton type="primary" @click="handleDrawSearch">筛选</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in draws" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <span class="truncate font-medium">{{ row.nickname || row.username || `#${row.user_id}` }}</span>
                <span class="flex-shrink-0 text-12px op-60">{{ row.created_at.slice(0, 16) }}</span>
              </div>
              <div class="mt-4px break-all text-12px">
                {{ row.prize_name }} · <span class="font-mono">{{ row.code }}</span>
              </div>
            </div>
            <div v-if="!draws.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="drawColumns"
              :data="draws"
              :loading="drawLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="drawPage"
              v-model:page-size="drawSize"
              :item-count="drawTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${drawTotal} 条`"
              @update:page="loadDraws"
              @update:page-size="handleDrawSearch"
            />
          </div>
        </NTabPane>
      </NTabs>
    </NCard>

    <NModal
      v-model:show="prizeModal"
      preset="card"
      :title="prizeEditingId ? '编辑奖品' : '新增奖品'"
      :style="{ width: modalWidth }"
    >
      <NForm label-placement="top">
        <NFormItem label="名称" required>
          <NInput v-model:value="prizeForm.name" maxlength="50" placeholder="奖品名称" />
        </NFormItem>
        <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
          <NGridItem>
            <NFormItem label="类型">
              <NInput v-model:value="prizeForm.card_type" maxlength="20" placeholder="通用" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="权重">
              <NInputNumber v-model:value="prizeForm.weight" :min="0" :max="1000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="prizeForm.sort_order" :min="-99999" :max="99999" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="启用">
              <NSwitch v-model:value="prizeForm.is_active" />
            </NFormItem>
          </NGridItem>
        </NGrid>
        <NFormItem label="描述">
          <NInput v-model:value="prizeForm.description" type="textarea" :rows="2" maxlength="255" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="prizeModal = false">取消</NButton>
          <NButton type="primary" :loading="prizeSaving" @click="savePrize">保存</NButton>
        </NSpace>
      </template>
    </NModal>

    <NModal v-model:show="quotaModal" preset="card" title="修改抽奖次数" :style="{ width: modalWidth }">
      <NForm label-placement="top">
        <NFormItem :label="quotaUser ? `${userName(quotaUser)} 的 quota` : 'quota'">
          <NInputNumber v-model:value="quotaValue" :min="-1" :max="9999" class="w-full" />
        </NFormItem>
        <div class="text-12px op-60">-1 = 跟随活动「每人上限」；0 表示不能再抽。</div>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="quotaModal = false">取消</NButton>
          <NButton type="primary" :loading="quotaSaving" @click="saveQuota">保存</NButton>
        </NSpace>
      </template>
    </NModal>

    <NModal v-model:show="showImport" preset="card" title="批量导入卡密" :style="{ width: modalWidth }">
      <NForm label-placement="top">
        <NFormItem label="奖品" required>
          <NSelect v-model:value="importPrize" :options="prizeOptions" placeholder="选择奖品" class="w-full" />
        </NFormItem>
        <NFormItem label="卡密" required>
          <NInput
            v-model:value="importText"
            type="textarea"
            :rows="8"
            placeholder="一行一个卡密，自动去重、跳过已存在的卡密"
            class="w-full font-mono"
          />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showImport = false">取消</NButton>
          <NButton type="primary" :loading="importing" @click="handleImport">导入</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
