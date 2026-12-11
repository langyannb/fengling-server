import { request } from '../request';

/** 软件列表（分页 + 关键字 + 分类） */
export function fetchGetApps(params: Api.Apps.SearchParams) {
  return request<Api.Apps.ListData>({ url: '/admin/apps', method: 'get', params });
}
