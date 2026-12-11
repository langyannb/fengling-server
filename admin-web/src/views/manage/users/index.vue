<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteUser, fetchGetUsers } from '@/service/api';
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

function handleEdit(row: Api.User.Item) {
  editing.value = row;
  showForm.value = true;
}

function handleDelete(row: Api.User.Item) {
  if (row.id === currentUserId) {
    window.$message?.warning('不能删除当前登录账号');
    return;
  }

  window.$dialog?.warning({
    title: '删除用户',
    content: `确定删除「${row.username}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteUser(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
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
    width: 130,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={8}>
        <NButton type="primary" ghost size="small" onClick={() => handleEdit(row)}>
          编辑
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

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="用户管理" :bordered="false" size="small">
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
            <NSpace :size="6">
              <NButton size="tiny" @click="handleEdit(row)">编辑</NButton>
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
  </div>
</template>

<style scoped></style>
