import { request } from '../request';

/** 软件列表（分页 + 关键字 + 分类） */
export function fetchGetApps(params: Api.Apps.SearchParams) {
  return request<Api.Apps.ListData>({ url: '/admin/apps', method: 'get', params });
}

/** 软件详情 */
export function fetchGetApp(id: number) {
  return request<Api.Apps.Item>({ url: `/admin/apps/${id}`, method: 'get' });
}

/** 保存软件 */
export function fetchUpdateApp(id: number, data: Api.Apps.UpdatePayload) {
  return request<Api.Apps.Item>({ url: `/admin/apps/${id}`, method: 'put', data });
}

/** 分类下拉（编辑页用） */
export function fetchGetCategoryOptions() {
  return request<Api.Apps.Category[]>({ url: '/admin/category-options' });
}

/** 上传图片 */
export function fetchUploadFile(file: File) {
  const data = new FormData();
  data.append('file', file);

  return request<{ url: string }>({ url: '/admin/upload', method: 'post', data });
}
