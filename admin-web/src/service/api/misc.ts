import { request } from '../request';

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
