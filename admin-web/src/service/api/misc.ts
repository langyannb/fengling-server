import { request } from '../request';

export function fetchGetComments(params: {
  page: number;
  pageSize: number;
  keyword?: string;
  app_id?: number | null;
}) {
  return request<Api.Misc.CommentList>({ url: '/admin/comments', method: 'get', params });
}

export function fetchDeleteComment(id: number) {
  return request<boolean>({ url: `/admin/comments/${id}`, method: 'delete' });
}

export function fetchGetCrashReports(params: { page: number; pageSize: number; keyword?: string }) {
  return request<Api.Misc.CrashList>({ url: '/admin/crash-reports', method: 'get', params });
}

export function fetchGetCrashReport(id: number) {
  return request<Api.Misc.CrashReport>({ url: `/admin/crash-reports/${id}`, method: 'get' });
}

export function fetchGetHarmReports(params: {
  page: number;
  pageSize: number;
  keyword?: string;
  status?: number | null;
}) {
  return request<Api.Misc.HarmList>({ url: '/admin/harm-reports', method: 'get', params });
}

export function fetchUpdateHarmStatus(id: number, status: number) {
  return request<Api.Misc.HarmReport>({ url: `/admin/harm-reports/${id}`, method: 'put', data: { status } });
}

export function fetchGetUcStatus() {
  return request<Api.Misc.UcStatus>({ url: '/admin/uc/status', method: 'get' });
}

export function fetchUcQr() {
  return request<Api.Misc.UcQr>({ url: '/admin/uc/qr', method: 'post' });
}

export function fetchUcQrPoll(token: string) {
  return request<Api.Misc.UcQrPoll>({ url: '/admin/uc/qr/poll', method: 'post', data: { token } });
}

export function fetchUcResolve(url: string, pwd: string) {
  return request<Api.Misc.UcResolve>({ url: '/admin/uc/resolve', method: 'post', data: { url, pwd } });
}

export function fetchUcImport(data: Api.Misc.UcImportPayload) {
  return request<{ app_id: number; files: number }>({ url: '/admin/uc/import', method: 'post', data });
}

export function fetchUcLogout() {
  return request<boolean>({ url: '/admin/uc/logout', method: 'post' });
}

export function fetchGetVideoConfig() {
  return request<Api.Misc.VideoConfig>({ url: '/admin/video-config', method: 'get' });
}

export function fetchUpdateVideoConfig(data: Api.Misc.VideoConfig) {
  return request<Api.Misc.VideoConfig>({ url: '/admin/video-config', method: 'put', data });
}

export function fetchGetVideoMessages(params: {
  page: number;
  pageSize: number;
  source?: '' | 'group' | 'pm';
}) {
  return request<Api.Misc.VideoList>({ url: '/admin/video-messages', method: 'get', params });
}

export function fetchDeleteVideoMessage(source: 'group' | 'pm', id: number) {
  return request<boolean>({ url: `/admin/video-messages/${source}/${id}`, method: 'delete' });
}

export function fetchGetVideoUsage() {
  return request<Api.Misc.VideoUsage>({ url: '/admin/video-usage', method: 'get' });
}

export function fetchCleanVideo(mode: 'over_limit' | 'all') {
  return request<Api.Misc.VideoCleanResult>({ url: '/admin/video-clean', method: 'post', data: { mode } });
}

/** 播放器配置 */
export function fetchGetPlayerApi() {
  return request<Api.Misc.PlayerApiConfig>({ url: '/admin/player/api', method: 'get' });
}

export function fetchSavePlayerApi(data: { url: string; headers: Record<string, string> }) {
  return request<Api.Misc.PlayerApiConfig>({ url: '/admin/player/api', method: 'put', data });
}

export function fetchGetPlayerReportKey() {
  return request<{ key: string }>({ url: '/admin/player/report-key', method: 'get' });
}

export function fetchSetPlayerReportKey(key: string) {
  return request<{ key: string }>({ url: '/admin/player/report-key', method: 'put', data: { key } });
}

export function fetchSetPlayerCache(data: Record<string, unknown>) {
  return request<Api.Misc.PlayerCacheRow>({ url: '/admin/player/cache', method: 'post', data });
}

export function fetchDeletePlayerCache(qiuId: string) {
  return request<{ deleted: number }>({
    url: `/admin/player/cache/${encodeURIComponent(qiuId)}`,
    method: 'delete'
  });
}

/** 仪表板 */
export function fetchGetDashboard() {
  return request<Api.Misc.DashboardData>({ url: '/admin/dashboard', method: 'get' });
}
