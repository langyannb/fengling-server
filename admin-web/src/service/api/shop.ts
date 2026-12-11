import { request } from '../request';

export function fetchGetProducts() {
  return request<Api.Shop.Product[]>({ url: '/admin/products', method: 'get' });
}

export function fetchSaveProduct(id: number | null, data: Api.Shop.ProductPayload) {
  return request<Api.Shop.Product>({
    url: id ? `/admin/products/${id}` : '/admin/products',
    method: id ? 'put' : 'post',
    data
  });
}

export function fetchDeleteProduct(id: number) {
  return request<boolean>({ url: `/admin/products/${id}`, method: 'delete' });
}

export function fetchGetOrders(params: {
  page: number;
  pageSize: number;
  status?: string;
  keyword?: string;
}) {
  return request<Api.Shop.OrderList>({ url: '/admin/orders', method: 'get', params });
}

export function fetchFulfillOrder(orderNo: string) {
  return request<Api.Shop.Order>({ url: `/admin/orders/${orderNo}/fulfill`, method: 'post' });
}

export function fetchCloseOrder(orderNo: string) {
  return request<Api.Shop.Order>({ url: `/admin/orders/${orderNo}/close`, method: 'post' });
}
