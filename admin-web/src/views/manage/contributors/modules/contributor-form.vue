<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchCreateContributor, fetchUpdateContributor } from '@/service/api';

defineOptions({ name: 'ContributorForm' });

const show = defineModel<boolean>('show', { required: true });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 440));
const gridCols = computed(() => (isMobile.value ? 1 : 2));
const contentStyle = computed(() => (isMobile.value ? { padding: '16px' } : undefined));
const footerStyle = computed(() =>
  isMobile.value
    ? { padding: '12px 16px', paddingBottom: 'calc(12px + env(safe-area-inset-bottom))' }
    : undefined
);

const props = defineProps<{ record: Api.Contributor.Item | null }>();

const emit = defineEmits<{ saved: [] }>();

const form = ref<Api.Contributor.Payload>({ qq: '', name: '', bio: '', sort_order: 0 });
const saving = ref(false);

watch(show, value => {
  if (!value) return;

  form.value = { qq: '', name: '', bio: '', sort_order: 0 };

  if (props.record) {
    form.value = {
      qq: props.record.qq,
      name: props.record.name,
      bio: props.record.bio,
      sort_order: props.record.sort_order
    };
  }
});

async function handleSave() {
  if (!form.value.qq.trim()) {
    window.$message?.error('QQ 不能为空');
    return;
  }

  saving.value = true;

  const { error } = props.record
    ? await fetchUpdateContributor(props.record.id, { ...form.value })
    : await fetchCreateContributor({ ...form.value });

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
    <NDrawerContent title="投稿人" closable :body-content-style="contentStyle" :footer-style="footerStyle">
      <NForm label-placement="top">
        <NFormItem label="QQ" required>
          <NInput v-model:value="form.qq" placeholder="QQ 号" maxlength="20" />
        </NFormItem>
        <NFormItem label="昵称">
          <NInput v-model:value="form.name" placeholder="昵称" maxlength="50" />
        </NFormItem>
        <NFormItem label="简介">
          <NInput v-model:value="form.bio" type="textarea" :rows="3" maxlength="255" placeholder="贡献说明" />
        </NFormItem>
        <NFormItem label="排序">
          <NInputNumber v-model:value="form.sort_order" class="w-full" />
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
