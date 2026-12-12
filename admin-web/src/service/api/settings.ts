import { request } from '../request';

export function fetchGetSettings() {
  return request<Api.Settings.Data>({ url: '/admin/settings', method: 'get' });
}

export function fetchUpdateSettings(data: Api.Settings.Data) {
  return request<Api.Settings.Data>({ url: '/admin/settings', method: 'put', data });
}

export function fetchSendTestMail(to: string) {
  return request<{ sent: boolean; to: string }>({
    url: '/admin/settings/test-mail',
    method: 'post',
    data: { to }
  });
}
