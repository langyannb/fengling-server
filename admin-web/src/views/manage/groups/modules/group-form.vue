<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchUpdateGroup, fetchUploadFile } from '@/service/api';
import GroupMembers from './group-members.vue';

defineOptions({ name: 'GroupForm' });

const show = defineModel<boolean>('show', { required: true });

const props = defineProps<{ record: Api.Social.Group | null }>();

const emit = defineEmits<{ saved: [] }>();

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 500));
const contentStyle = computed(() => (isMobile.value ? { padding: '16px' } : undefined));
const footerStyle = computed(() =>
  isMobile.value ? { padding: '12px 16px', paddingBottom: 'calc(12px + env(safe-area-inset-bottom))' } : undefined
);

const form = ref<Api.Social.GroupPayload>({
  name: '',
  icon: '',
  description: '',
  notice: '',
  sort_order: 0,
  is_active: true,
  all_muted: false
});

const saving = ref(false);
const uploading = ref(false);
const showMembers = ref(false);
const iconInput = ref<HTMLInputElement>();

watch(show, value => {
  if (!value) return;

  form.value = { name: '', icon: '', description: '', notice: '', sort_order: 0, is_active: true, all_muted: false };

  if (props.record) {
    form.value = {
      name: props.record.name,
      icon: props.record.icon,
      description: props.record.description,
      notice: props.record.notice || '',
      sort_order: props.record.sort_order,
      is_active: props.record.is_active,
      all_muted: props.record.all_muted
    };
  }
});

async function handleIconChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  (event.target as HTMLInputElement).value = '';

  if (!file) return;

  uploading.value = true;
  const { data, error } = await fetchUploadFile(file);
  uploading.value = false;

  if (error || !data) {
    window.$message?.error('上传失败');
    return;
  }

  form.value.icon = data.url;
}

async function handleSave() {
  if (!props.record) return;

  if (!form.value.name.trim()) {
    window.$message?.error('群名不能为空');
    return;
  }

  saving.value = true;
  const { error } = await fetchUpdateGroup(props.record.id, { ...form.value });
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
    <NDrawerContent title="编辑群组" closable :body-content-style="contentStyle" :footer-style="footerStyle">
      <NForm label-placement="top">
        <NFormItem label="群名" required>
          <NInput v-model:value="form.name" placeholder="群名称" maxlength="50" />
        </NFormItem>

        <NFormItem label="群头像">
          <div class="flex items-center gap-12px">
            <img v-if="form.icon" :src="form.icon" class="size-64px rd-8px object-cover" />
            <NButton :loading="uploading" @click="iconInput?.click()">上传头像</NButton>
            <input ref="iconInput" type="file" accept="image/*" class="hidden" @change="handleIconChange" />
          </div>
        </NFormItem>

        <NFormItem label="简介">
          <NInput v-model:value="form.description" placeholder="群简介" maxlength="255" />
        </NFormItem>

        <NFormItem label="群公告">
          <NInput v-model:value="form.notice" type="textarea" :rows="5" placeholder="群公告" />
        </NFormItem>

        <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="form.sort_order" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="启用">
              <NSwitch v-model:value="form.is_active" />
            </NFormItem>
          </NGridItem>
        </NGrid>

        <NFormItem label="全体禁言">
          <NSwitch v-model:value="form.all_muted" />
        </NFormItem>
      </NForm>

      <template #footer>
        <NSpace>
          <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
          <NButton v-if="record" @click="showMembers = true">成员管理</NButton>
          <NButton @click="show = false">取消</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>

  <GroupMembers v-model:show="showMembers" :group="record" />
</template>

<style scoped></style>
