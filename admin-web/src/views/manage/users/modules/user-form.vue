<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchUpdateUser } from '@/service/api';

defineOptions({ name: 'UserForm' });

const show = defineModel<boolean>('show', { required: true });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 420));
const gridCols = computed(() => (isMobile.value ? 1 : 2));
const contentStyle = computed(() => (isMobile.value ? { padding: '16px' } : undefined));
const footerStyle = computed(() =>
  isMobile.value
    ? { padding: '12px 16px', paddingBottom: 'calc(12px + env(safe-area-inset-bottom))' }
    : undefined
);

const props = defineProps<{ record: Api.User.Item | null }>();

const emit = defineEmits<{ saved: [] }>();

const form = ref<Api.User.Payload>({ nickname: '', bio: '', tags: '', role: 'user', is_active: true });
const saving = ref(false);

const roleOptions: { label: string; value: Api.User.Role }[] = [
  { label: '普通用户', value: 'user' },
  { label: '管理员', value: 'admin' }
];

watch(show, value => {
  if (!value) return;

  form.value = { nickname: '', bio: '', tags: '', role: 'user', is_active: true };

  if (props.record) {
    form.value = {
      nickname: props.record.nickname,
      bio: props.record.bio,
      tags: props.record.tags,
      role: props.record.role,
      is_active: props.record.is_active
    };
  }
});

async function handleSave() {
  if (!props.record) return;

  saving.value = true;
  const { error } = await fetchUpdateUser(props.record.id, { ...form.value });
  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('保存成功');
  show.value = false;
  emit('saved');
}
</script>

<template>
  <NDrawer v-model:show="show" :width="drawerWidth">
    <NDrawerContent title="编辑用户" closable :body-content-style="contentStyle" :footer-style="footerStyle">
      <NForm label-placement="top">
        <NFormItem label="用户名">
          <NInput :value="record?.username || ''" disabled />
        </NFormItem>
        <NFormItem label="邮箱">
          <NInput :value="record?.email || ''" disabled />
        </NFormItem>
        <NFormItem label="昵称">
          <NInput v-model:value="form.nickname" placeholder="昵称" maxlength="50" />
        </NFormItem>
        <NFormItem label="简介">
          <NInput v-model:value="form.bio" type="textarea" :rows="2" maxlength="255" placeholder="用户简介" />
        </NFormItem>
        <NFormItem label="标签">
          <NInput v-model:value="form.tags" maxlength="255" placeholder="逗号分隔，如：官方,已核实" />
        </NFormItem>
        <NFormItem label="角色">
          <NSelect v-model:value="form.role" :options="roleOptions" />
        </NFormItem>
        <NFormItem label="启用">
          <NSwitch v-model:value="form.is_active" />
        </NFormItem>
      </NForm>

      <template #footer>
        <NSpace>
          <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
          <NButton @click="show = false">取消</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
