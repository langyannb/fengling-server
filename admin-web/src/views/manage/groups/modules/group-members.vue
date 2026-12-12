<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetGroupMembers, fetchRemoveGroupMember } from '@/service/api';

defineOptions({ name: 'GroupMembers' });

const show = defineModel<boolean>('show', { required: true });
const props = defineProps<{ group: Api.Social.Group | null }>();

const isMobile = useMediaQuery('(max-width: 767px)');
const width = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '640px'));

const loading = ref(false);
const keyword = ref('');
const items = ref<Api.Social.GroupMember[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(30);

function roleText(role: string) {
  return { owner: '群主', admin: '管理员', member: '成员' }[role] || role;
}

async function load() {
  if (!props.group) return;

  loading.value = true;
  const { data, error } = await fetchGetGroupMembers(props.group.id, {
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined
  });
  loading.value = false;

  if (error || !data) {
    window.$message?.error('成员加载失败');
    return;
  }

  items.value = data.items;
  total.value = data.total;
}

function search() {
  page.value = 1;
  load();
}

function removeMember(row: Api.Social.GroupMember) {
  if (!props.group) return;

  window.$dialog?.warning({
    title: '移出群成员',
    content: `确定把「${row.nickname || row.username}」移出「${props.group.name}」吗？`,
    positiveText: '移出',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchRemoveGroupMember(props.group!.id, row.id);

      if (error) {
        window.$message?.error('移出失败');
        return;
      }

      window.$message?.success('已移出');
      load();
    }
  });
}

watch(show, value => {
  if (!value) return;
  keyword.value = '';
  page.value = 1;
  items.value = [];
  load();
});
</script>

<template>
  <NModal v-model:show="show" preset="card" :title="group ? `成员 · ${group.name}` : '群成员'" :style="{ width }">
    <NSpace class="mb-12px" align="center">
      <NInput
        v-model:value="keyword"
        placeholder="搜索用户名/昵称"
        clearable
        class="flex-1"
        @keyup.enter="search"
        @clear="search"
      />
      <NButton type="primary" @click="search">搜索</NButton>
    </NSpace>

    <NSpin :show="loading">
      <div class="flex max-h-60vh flex-col gap-8px overflow-y-auto">
        <div
          v-for="row in items"
          :key="row.id"
          class="rounded-8px bg-#f7f8fa p-10px dark:bg-#1f1f23"
        >
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.nickname || row.username }}</span>
                <NTag size="tiny" :type="row.group_role === 'member' ? 'default' : 'success'">
                  {{ roleText(row.group_role) }}
                </NTag>
              </div>
              <div class="mt-2px truncate text-12px op-60">
                @{{ row.username }} · #{{ row.id }} · 加入 {{ row.joined_at.slice(0, 10) }}
              </div>
              <div v-if="row.tags.length" class="mt-4px flex flex-wrap gap-4px">
                <NTag v-for="tag in row.tags" :key="tag" size="tiny" :bordered="false">{{ tag }}</NTag>
              </div>
            </div>
            <NButton size="tiny" type="error" ghost class="flex-shrink-0" @click="removeMember(row)">移出</NButton>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无成员</div>
      </div>
    </NSpin>

    <div class="mt-12px flex items-center justify-between">
      <span class="text-12px op-60">共 {{ total }} 人</span>
      <NPagination
        v-model:page="page"
        v-model:page-size="pageSize"
        :item-count="total"
        :page-sizes="[30, 60]"
        @update:page="load"
        @update:page-size="search"
      />
    </div>
  </NModal>
</template>

<style scoped></style>
