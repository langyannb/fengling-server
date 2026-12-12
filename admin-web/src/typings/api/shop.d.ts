declare namespace Api {
  namespace Shop {
    type Kind = 'exchange_quota' | 'points_pack';
    type OrderStatus = 'pending' | 'paid' | 'failed' | 'closed';

    interface Product {
      id: number;
      name: string;
      kind: Kind;
      points: number;
      quota: number;
      price_cents: number;
      price: string;
      enabled: boolean;
      sort_order: number;
      description: string;
      created_at: string;
    }

    interface ProductPayload {
      name: string;
      kind: Kind;
      points: number;
      quota: number;
      price_cents: number;
      enabled: boolean;
      sort_order: number;
      description: string;
    }

    interface Order {
      order_no: string;
      user_id: number;
      user_name: string;
      username: string;
      product_id: number;
      product_name: string;
      points: number;
      money: string;
      money_cents: number;
      qr: string;
      pay_url: string;
      pay_type: string;
      status: OrderStatus;
      trade_no: string;
      paid_at: string;
      created_at: string;
    }

    interface OrderList {
      items: Order[];
      total: number;
      page: number;
      pageSize: number;
    }
  }
}
