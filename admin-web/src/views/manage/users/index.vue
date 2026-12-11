<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import dayjs from 'dayjs';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import {
  fetchDeleteTagPreset,
  fetchDeleteUser,
  fetchGetTagPresets,
  fetchGetUserDeletePreview,
  fetchGetUsers,
  fetchMuteUser,
  fetchSaveTagPreset,
  fetchSetUserTags,
  fetchUnmuteUser
} from '@/service/api';
import { useAuthStore } from '@/store/modules/auth';
import UserForm from './modules/user-form.vue';

defineOptions({ name: 'ManageUsers' });

const isMobile = useMediaQuery('(max-width: 767px)');
const authStore = useAuthStore();

const loading = ref(false);
const items = ref<Api.User.Item[]>([]);
const total = ref(0);

const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const role = ref<Api.User.Role | ''>('');
const isActive = ref<number | ''>('');

const showForm = ref(false);
const editing = ref<Api.User.Item | null>(null);

const presets = ref<string[]>([]);
const usedTags = ref<string[]>([]);
const newTag = ref('');
const savingTag = ref(false);

const showTagEditor = ref(false);
const tagUser = ref<Api.User.Item | null>(null);
const tagText = ref('');
const tagSaving = ref(false);

const showMute = ref(false);
const muteUser = ref<Api.User.Item | null>(null);
const muteUntil = ref<number | null>(null);
const muteReason = ref('');
const muteSaving = ref(false);

const roleOptions = [
  { label: '全部角色', value: '' },
  { label: '管理员', value: 'admin' },
  { label: '普通用户', value: 'user' }
];

const activeOptions = [
  { label: '全部状态', value: '' },
  { label: '已启用', value: 1 },
  { label: '已停用', value: 0 }
];

const currentUserId = Number(authStore.userInfo.userId);

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetUsers({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    role: role.value || undefined,
    is_active: isActive.value === '' ? undefined : isActive.value
  });

  if (!error && data) {
    items.value = data.items;
    total.value = data.total;
  } else {
    window.$message?.error('加载失败');
  }

  loading.value = false;
}

function handleSearch() {
  page.value = 1;
  getData();
}

async function loadTagPresets() {
  const { data, error } = await fetchGetTagPresets();

  if (!error && data) {
    presets.value = data.presets;
    usedTags.value = data.used;
  }
}

async function addPreset() {
  const tag = newTag.value.trim();
  if (!tag) return;

  savingTag.value = true;
  const { data, error } = await fetchSaveTagPreset(tag);
  savingTag.value = false;

  if (error || !data) {
    window.$message?.error('添加失败');
    return;
  }

  presets.value = data.presets;
  newTag.value = '';
  loadTagPresets();
}

async function removePreset(tag: string) {
  const { data, error } = await fetchDeleteTagPreset(tag);

  if (error || !data) {
    window.$message?.error('删除失败');
    return;
  }

  presets.value = data.presets;
  loadTagPresets();
}

function openTagEditor(row: Api.User.Item) {
  tagUser.value = row;
  tagText.value = row.tags || '';
  showTagEditor.value = true;
}

function appendTag(tag: string) {
  const current = tagText.value
    .split(/[,，、]+/)
    .map(item => item.trim())
    .filter(Boolean);

  if (!current.includes(tag)) {
    current.push(tag);
  }

  tagText.value = current.slice(0, 5).join(',');
}

async function saveTags() {
  if (!tagUser.value) return;

  tagSaving.value = true;
  const { error } = await fetchSetUserTags(tagUser.value.id, tagText.value);
  tagSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('标签已保存');
  showTagEditor.value = false;
  getData();
  loadTagPresets();
}

function openMute(row: Api.User.Item) {
  muteUser.value = row;
  muteUntil.value = null;
  muteReason.value = '';
  showMute.value = true;
}

async function saveMute() {
  if (!muteUser.value) return;

  muteSaving.value = true;
  const { error } = await fetchMuteUser(muteUser.value.id, {
    until_at: muteUntil.value ? dayjs(muteUntil.value).format('YYYY-MM-DD HH:mm:ss') : null,
    reason: muteReason.value || undefined
  });
  muteSaving.value = false;

  if (error) {
    window.$message?.error('禁言失败');
    return;
  }

  window.$message?.success('已禁言');
  showMute.value = false;
}

async function unmuteCurrent() {
  if (!muteUser.value) return;

  muteSaving.value = true;
  const { error } = await fetchUnmuteUser(muteUser.value.id);
  muteSaving.value = false;

  if (error) {
    window.$message?.error('解除失败');
    return;
  }

  window.$message?.success('已解除禁言');
  showMute.value = false;
}

async function handleDelete(row: Api.User.Item) {
  if (row.id === currentUserId) {
    window.$message?.warning('不能删除当前登录账号');
    return;
  }

  const { data: preview, error } = await fetchGetUserDeletePreview(row.id);

  if (error || !preview) {
    window.$message?.error('无法获取删除影响范围');
    return;
  }

  window.$dialog?.warning({
    title: '删除用户',
    content: `确定删除「${row.username}」？将同时删除：群消息 ${preview.social_messages} 条、私聊消息 ${preview.pm_messages} 条、会话 ${preview.pm_conversations} 个、通知 ${preview.notifications} 条、抽奖记录 ${preview.lottery_draws} 条；评论 ${preview.comments} 条改为已删除。此操作不可撤销。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error: err, data } = await fetchDeleteUser(row.id);

      if (err || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
      loadTagPresets();
    }
  });
}

function handleEdit(row: Api.User.Item) {
  editing.value = row;
  showForm.value = true;
}

const columns: DataTableColumns<Api.User.Item> = [
  { key: 'username', title: '用户名', minWidth: 130, ellipsis: { tooltip: true } },
  { key: 'nickname', title: '昵称', minWidth: 110, render: row => row.nickname || '-' },
  {
    key: 'role',
    title: '角色',
    width: 100,
    align: 'center',
    render: row => (
      <NTag type={row.role === 'admin' ? 'success' : 'default'} size="small">
        {row.role === 'admin' ? '管理员' : '用户'}
      </NTag>
    )
  },
  { key: 'email', title: '邮箱', minWidth: 170, ellipsis: { tooltip: true }, render: row => row.email || '-' },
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
    key: 'created_at',
    title: '注册时间',
    width: 160,
    render: row => row.created_at.slice(0, 16)
  },
  {
    key: 'operate',
    title: '操作',
    width: 240,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={4}>
        <NButton type="primary" ghost size="small" onClick={() => handleEdit(row)}>
          编辑
        </NButton>
        <NButton size="small" onClick={() => openTagEditor(row)}>
          标签
        </NButton>
        <NButton size="small" type="warning" ghost onClick={() => openMute(row)}>
          禁言
        </NButton>
        <NButton
          type="error"
          ghost
          size="small"
          disabled={row.id === currentUserId}
          onClick={() => handleDelete(row)}
        >
          删除
        </NButton>
      </NSpace>
    )
  }
];

onMounted(() => {
  getData();
  loadTagPresets();
});
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="用户管理" :bordered="false" size="small">
      <div class="mb-16px rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
        <div class="mb-8px text-13px font-medium">标签预设</div>
        <div class="flex flex-wrap items-center gap-8px">
          <NTag
            v-for="tag in presets"
            :key="tag"
            size="small"
            closable
            :bordered="false"
            @close="removePreset(tag)"
          >
            {{ tag }}
          </NTag>
          <span v-if="!presets.length" class="text-12px op-60">暂无预设，输入后添加</span>
          <NInput v-model:value="newTag" size="small" placeholder="新标签" style="width: 120px" @keyup.enter="addPreset" />
          <NButton size="small" type="primary" ghost :loading="savingTag" @click="addPreset">添加</NButton>
        </div>
        <div v-if="usedTags.length" class="mt-8px flex flex-wrap gap-6px text-12px op-60">
          已用：
          <NTag v-for="tag in usedTags" :key="tag" size="tiny" :bordered="false">{{ tag }}</NTag>
        </div>
      </div>

      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索用户名/昵称/邮箱"
          clearable
          style="width: 230px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="role" :options="roleOptions" style="width: 130px" @update:value="handleSearch" />
        <NSelect v-model:value="isActive" :options="activeOptions" style="width: 130px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.username }}</span>
                <NTag :type="row.role === 'admin' ? 'success' : 'default'" size="tiny">
                  {{ row.role === 'admin' ? '管理员' : '用户' }}
                </NTag>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '启用' : '停用' }}
                </NTag>
              </div>
              <div class="mt-4px truncate text-12px op-60">
                {{ row.nickname || '无昵称' }} · {{ row.email || '无邮箱' }}
              </div>
            </div>
            <NSpace :size="4" class="flex-wrap justify-end">
              <NButton size="tiny" @click="handleEdit(row)">编辑</NButton>
              <NButton size="tiny" @click="openTagEditor(row)">标签</NButton>
              <NButton size="tiny" type="warning" ghost @click="openMute(row)">禁言</NButton>
              <NButton
                size="tiny"
                type="error"
                ghost
                :disabled="row.id === currentUserId"
                @click="handleDelete(row)"
              >
                删除
              </NButton>
            </NSpace>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无数据</div>
      </div>

      <NDataTable
        v-else
        :columns="columns"
        :data="items"
        :loading="loading"
        :row-key="row => row.id"
        :bordered="false"
        size="small"
      />

      <div class="mt-16px flex justify-end">
        <NPagination
          v-model:page="page"
          v-model:page-size="pageSize"
          :item-count="total"
          :page-sizes="[10, 20, 50]"
          show-size-picker
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>

    <UserForm v-model:show="showForm" :record="editing" @saved="getData" />

    <NModal v-model:show="showTagEditor" preset="card" title="设置标签" :style="{ width: isMobile ? 'calc(100vw - 24px)' : '520px' }">
      <NForm label-placement="top">
        <NFormItem :label="tagUser ? `${tagUser.username} 的标签` : '标签'">
          <NInput v-model:value="tagText" maxlength="255" placeholder="逗号分隔，最多 5 个，每个不超过 10 字" />
        </NFormItem>
        <div class="flex flex-wrap gap-6px">
          <NTag
            v-for="tag in presets"
            :key="tag"
            size="small"
            class="cursor-pointer"
            :bordered="false"
            @click="appendTag(tag)"
          >
            + {{ tag }}
          </NTag>
        </div>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showTagEditor = false">取消</NButton>
          <NButton type="primary" :loading="tagSaving" @click="saveTags">保存</NButton>
        </NSpace>
      </template>
    </NModal>

    <NModal v-model:show="showMute" preset="card" title="禁言用户" :style="{ width: isMobile ? 'calc(100vw - 24px)' : '520px' }">
      <NForm label-placement="top">
        <NFormItem label="禁言到">
          <NDatePicker
            v-model:value="muteUntil"
            type="datetime"
            clearable
            class="w-full"
            placeholder="留空 = 永久禁言"
          />
        </NFormItem>
        <NFormItem label="原因">
          <NInput v-model:value="muteReason" maxlength="60" placeholder="可选" />
        </NFormItem>
        <div class="text-12px op-60">全站禁言（group_id=0）。解除禁言点右下角按钮。</div>
      </NForm>
      <template #footer>
        <NSpace justify="space-between">
          <NButton type="warning" ghost :loading="muteSaving" @click="unmuteCurrent">解除禁言</NButton>
          <NSpace>
            <NButton @click="showMute = false">取消</NButton>
            <NButton type="primary" :loading="muteSaving" @click="saveMute">保存</NButton>
          </NSpace>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
