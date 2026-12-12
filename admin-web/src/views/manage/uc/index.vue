<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import QRCode from 'qrcode';
import {
  fetchGetCategoryOptions,
  fetchGetUcStatus,
  fetchUcImport,
  fetchUcLogout,
  fetchUcQr,
  fetchUcQrPoll,
  fetchUcResolve,
  fetchUploadFile
} from '@/service/api';

defineOptions({ name: 'ManageUc' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const status = ref<Api.Misc.UcStatus | null>(null);

const qrLoading = ref(false);
const qrImg = ref('');
const qrTip = ref('');
let qrToken = '';
let timer: ReturnType<typeof setInterval> | null = null;

const url = ref('');
const pwd = ref('');
const resolving = ref(false);
const resolved = ref<Api.Misc.UcResolve | null>(null);

const categories = ref<{ label: string; value: number }[]>([]);
const importing = ref(false);
const uploading = ref(false);
const iconInput = ref<HTMLInputElement>();
const form = ref<Api.Misc.UcImportPayload>({
  url: '',
  pwd: '',
  name: '',
  category_id: null,
  version: '',
  package_name: '',
  description: '',
  icon: ''
});

const gridCols = computed(() => (isMobile.value ? 1 : 2));

async function loadStatus() {
  loading.value = true;
  const { data, error } = await fetchGetUcStatus();

  if (!error && data) status.value = data;
  loading.value = false;
}

function stopQr() {
  if (timer) {
    clearInterval(timer);
    timer = null;
  }
  qrToken = '';
}

async function startQr() {
  stopQr();
  qrLoading.value = true;
  qrImg.value = '';
  qrTip.value = '';

  const { data, error } = await fetchUcQr();
  qrLoading.value = false;

  if (error || !data) {
    window.$message?.error('获取二维码失败');
    return;
  }

  qrToken = data.token;
  qrImg.value = await QRCode.toDataURL(data.qr_url, { width: 260, margin: 1 });
  qrTip.value = '请用手机 UC 浏览器 / UC 网盘 App 扫码，并在手机上确认登录';
  timer = setInterval(pollQr, 3000);
}

async function pollQr() {
  if (!qrToken) return;

  const { data, error } = await fetchUcQrPoll(qrToken);

  if (error || !data) return;

  if (data.state === 'scanned') {
    qrTip.value = '已扫码，请在手机上点击确认登录';
  }

  if (data.state === 'ok') {
    stopQr();
    qrImg.value = '';
    window.$message?.success(`登录成功${data.nickname ? `：${data.nickname}` : ''}`);
    loadStatus();
  }
}

async function logout() {
  window.$dialog?.warning({
    title: '退出 UC 登录',
    content: '退出后需要重新扫码才能解析 UC 分享。确定继续？',
    positiveText: '退出',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchUcLogout();

      if (error) {
        window.$message?.error('退出失败');
        return;
      }

      stopQr();
      qrImg.value = '';
      window.$message?.success('已退出');
      loadStatus();
    }
  });
}

async function handleResolve() {
  if (!url.value.trim()) {
    window.$message?.error('请填写 UC 分享链接');
    return;
  }

  resolving.value = true;
  const { data, error } = await fetchUcResolve(url.value.trim(), pwd.value.trim());
  resolving.value = false;

  if (error || !data) {
    resolved.value = null;
    window.$message?.error('解析失败，请检查登录状态或提取码');
    return;
  }

  resolved.value = data;
  form.value = {
    url: url.value.trim(),
    pwd: pwd.value.trim(),
    name: data.suggest.name,
    category_id: null,
    version: data.suggest.version,
    package_name: '',
    description: '',
    icon: ''
  };
  window.$message?.success(`解析到 ${data.files.length} 个文件`);
}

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

async function handleImport() {
  if (!resolved.value) {
    window.$message?.error('请先解析分享链接');
    return;
  }

  if (!form.value.name.trim()) {
    window.$message?.error('软件名称不能为空');
    return;
  }

  importing.value = true;
  const { data, error } = await fetchUcImport({ ...form.value });
  importing.value = false;

  if (error || !data) {
    window.$message?.error('导入失败');
    return;
  }

  window.$message?.success(`已导入，软件 ID ${data.app_id}`);
}

onMounted(async () => {
  loadStatus();

  const { data } = await fetchGetCategoryOptions();
  if (data) categories.value = data.map(item => ({ label: item.name, value: item.id }));
});

onBeforeUnmount(stopQr);
</script>

<template>
  <div class="p-16px">
    <NCard title="UC 网盘" :bordered="false" size="small">
      <NAlert type="info" :bordered="false" class="mb-16px">
        UC 分享必须用账号登录后解析。扫码登录一次即可长期使用，凭据只保存在本服务器。
      </NAlert>

      <NDescriptions :column="1" label-placement="left" bordered size="small">
        <NDescriptionsItem label="登录状态">
          <NTag :type="status?.logged_in ? 'success' : 'default'" size="small">
            {{ status?.logged_in ? '已登录' : '未登录' }}
          </NTag>
        </NDescriptionsItem>
        <NDescriptionsItem label="账号昵称">{{ status?.nickname || '—' }}</NDescriptionsItem>
        <NDescriptionsItem label="账号">{{ status?.account || '—' }}</NDescriptionsItem>
        <NDescriptionsItem label="登录时间">{{ status?.login_time_text || '—' }}</NDescriptionsItem>
        <NDescriptionsItem label="凭据大小">
          {{ status?.cookie_len ? `${status.cookie_len} 字节` : '—' }}
        </NDescriptionsItem>
      </NDescriptions>

      <NSpace class="mt-16px">
        <NButton type="primary" :loading="qrLoading" @click="startQr">
          {{ status?.logged_in ? '重新扫码' : '扫码登录' }}
        </NButton>
        <NButton :disabled="loading" @click="loadStatus">刷新状态</NButton>
        <NButton type="error" ghost :disabled="!status?.logged_in" @click="logout">退出登录</NButton>
      </NSpace>

      <div v-if="qrImg" class="mt-16px flex flex-col items-center gap-8px">
        <img :src="qrImg" alt="UC 登录二维码" class="h-260px w-260px" />
        <div class="text-14px op-70">{{ qrTip }}</div>
        <NButton size="small" text @click="stopQr(); qrImg = ''">收起二维码</NButton>
      </div>

      <NDivider>分享解析</NDivider>

      <NSpace vertical>
        <NInput v-model:value="url" placeholder="UC 分享链接，例如 https://drive.uc.cn/s/xxxx" clearable />
        <NSpace>
          <NInput v-model:value="pwd" placeholder="提取码（没有可留空）" style="width: 200px" clearable />
          <NButton type="primary" :loading="resolving" @click="handleResolve">解析</NButton>
        </NSpace>
      </NSpace>

      <div v-if="resolved" class="mt-16px">
        <NAlert type="success" :bordered="false" class="mb-12px">
          共 {{ resolved.files.length }} 个文件，主文件「{{ resolved.suggest.file || '无' }}」
          {{ resolved.suggest.has_apk ? '，包含 APK' : '' }}
        </NAlert>

        <div class="max-h-50vh overflow-auto rounded-8px bg-#f7f8fa p-8px dark:bg-#1f1f23">
          <div
            v-for="file in resolved.files"
            :key="file.fid + file.name"
            class="flex items-center justify-between gap-8px border-b border-#e5e7eb py-6px text-12px last:border-0 dark:border-#333"
          >
            <span class="truncate">{{ file.parent ? `${file.parent} / ` : '' }}{{ file.name }}</span>
            <span class="flex-shrink-0 op-60">{{ file.isdir ? '文件夹' : `${file.size_mb} MB` }}</span>
          </div>
        </div>

        <NDivider>导入软件</NDivider>

        <NForm label-placement="top" class="max-w-720px">
          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="名称" required>
                <NInput v-model:value="form.name" placeholder="软件名称" maxlength="100" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="分类">
                <NSelect v-model:value="form.category_id" :options="categories" placeholder="选择分类" clearable />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="版本">
                <NInput v-model:value="form.version" placeholder="1.0.0" maxlength="50" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="包名">
                <NInput v-model:value="form.package_name" placeholder="com.example.app" maxlength="100" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NFormItem label="描述">
            <NInput v-model:value="form.description" type="textarea" :rows="3" placeholder="软件描述" />
          </NFormItem>

          <NFormItem label="图标">
            <div class="flex items-center gap-12px">
              <img v-if="form.icon" :src="form.icon" class="size-56px rd-8px object-cover" />
              <NInput v-model:value="form.icon" placeholder="图标 URL，或上传" class="max-w-300px" />
              <NButton :loading="uploading" @click="iconInput?.click()">上传</NButton>
              <input ref="iconInput" type="file" accept="image/*" class="hidden" @change="handleIconChange" />
            </div>
          </NFormItem>

          <NButton type="primary" :loading="importing" @click="handleImport">导入到软件库</NButton>
        </NForm>
      </div>
    </NCard>
  </div>
</template>

<style scoped></style>
