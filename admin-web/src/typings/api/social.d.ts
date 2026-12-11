declare namespace Api {
  namespace Social {
    interface PageQuery {
      page: number;
      pageSize: number;
      keyword?: string;
    }

    interface Group {
      id: number;
      name: string;
      icon: string;
      description: string;
      notice: string;
      sort_order: number;
      is_active: boolean;
      all_muted: boolean;
      created_at: string;
      member_count: number | null;
    }

    interface GroupList {
      items: Group[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface GroupPayload {
      name: string;
      icon: string;
      description: string;
      notice: string;
      sort_order: number;
      is_active: boolean;
      all_muted: boolean;
    }

    interface GroupMember {
      id: number;
      username: string;
      nickname: string;
      avatar: string;
      tags: string[];
      global_role: string;
      group_role: string;
      joined_at: string;
    }

    interface GroupMemberList {
      items: GroupMember[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface Message {
      id: number;
      group_id: number;
      user_id: number;
      content: string | null;
      image: string;
      msg_type: string;
      is_recalled: boolean;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface MessageList {
      items: Message[];
      total: number;
      page: number;
      pageSize: number;
      groups: { id: number; name: string }[];
    }

    interface PmUser {
      id: number;
      username: string | null;
      nickname: string | null;
    }

    interface Pm {
      id: number;
      user_a: PmUser;
      user_b: PmUser;
      last_message: string;
      last_at: string | null;
      created_at: string;
    }

    interface PmList {
      items: Pm[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface PmMessage {
      id: number;
      conv_id: number;
      from_user: number;
      to_user: number;
      content: string | null;
      image: string;
      msg_type: string;
      is_recalled: boolean;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface PmMessageList {
      items: PmMessage[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface Notification {
      id: number;
      user_id: number;
      title: string;
      content: string | null;
      type: string;
      link: string;
      is_read: boolean;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface NotificationList {
      items: Notification[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface NotificationPayload {
      title: string;
      content: string;
      type: string;
      link: string;
      target: 'user' | 'all';
      user_id: number | null;
    }

    interface LotteryConfig {
      enabled: boolean;
      title: string;
      content: string;
      per_user_limit: number;
      daily_limit: number;
      week_limit: number;
      cooldown_seconds: number;
      success_text: string;
      empty_text: string;
      show_stock: boolean;
    }

    interface Prize {
      id: number;
      name: string;
      card_type: string;
      description: string;
      sort_order: number;
      weight: number;
      is_active: boolean;
      code_total: number;
      code_used: number;
      left: number;
      draw_count: number;
    }

    interface PrizePayload {
      name: string;
      card_type: string;
      description: string;
      sort_order: number;
      weight: number;
      is_active: boolean;
    }

    interface LotteryUser {
      id: number;
      username: string;
      nickname: string;
      lottery_quota: number;
      drawn: number;
      left: number;
      created_at: string;
    }

    interface LotteryUserList {
      items: LotteryUser[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface Code {
      id: number;
      prize_id: number;
      code: string;
      user_id: number;
      used_at: string | null;
      created_at: string;
      prize_name: string | null;
    }

    interface CodeList {
      items: Code[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface Draw {
      id: number;
      user_id: number;
      prize_id: number;
      code: string;
      created_at: string;
      username: string | null;
      nickname: string | null;
      prize_name: string | null;
    }

    interface DrawList {
      items: Draw[];
      total: number;
      page: number;
      pageSize: number;
    }
  }
}
