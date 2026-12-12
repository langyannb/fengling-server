declare namespace Api {
  namespace Contributor {
    interface Item {
      id: number;
      qq: string;
      name: string;
      bio: string;
      sort_order: number;
      avatar: string;
      app_count: number;
    }

    interface Payload {
      qq: string;
      name: string;
      bio: string;
      sort_order: number;
    }

    interface ListData {
      items: Item[];
      total: number;
      page: number;
      pageSize: number;
    }
  }

  namespace User {
    type Role = 'user' | 'admin';
    interface Item {
      id: number;
      username: string;
      nickname: string;
      email: string | null;
      avatar: string;
      bio: string;
      tags: string;
      role: Role;
      is_active: boolean;
      created_at: string;
      last_login_at: string;
    }

    interface Payload {
      nickname: string;
      bio: string;
      tags: string;
      role: Role;
      is_active: boolean;
    }

    interface DeletePreview {
      social_messages: number;
      pm_messages: number;
      pm_conversations: number;
      comments: number;
      group_memberships: number;
      notifications: number;
      lottery_draws: number;
    }

    interface MutePayload {
      group_id?: number;
      until_at?: string | null;
      minutes?: number;
      reason?: string;
    }

    interface TagData {
      presets: string[];
      used: string[];
    }

    interface ListData {
      items: Item[];
      total: number;
      page: number;
      pageSize: number;
    }
  }

  namespace Points {
    type Type = 'checkin' | 'invite' | 'task' | 'admin' | 'exchange' | 'purchase';
    interface UserRow {
      id: number;
      username: string;
      nickname: string;
      points: number;
      checkin_count: number;
      invite_count: number;
      created_at: string;
    }

    interface UserList {
      items: UserRow[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface Log {
      id: number;
      user_id: number;
      amount: number;
      balance_after: number;
      type: Type;
      ref_id: number;
      note: string;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface LogList {
      items: Log[];
      total: number;
      page: number;
      pageSize: number;
      types: Type[];
    }
  }

  namespace Invite {
    interface Record {
      id: number;
      code: string;
      inviter_id: number;
      invitee_id: number;
      inviter_name: string;
      inviter_username: string;
      invitee_name: string;
      invitee_username: string;
      inviter_points: number;
      invitee_points: number;
      created_at: string;
    }

    interface List {
      items: Record[];
      total: number;
      page: number;
      pageSize: number;
    }
  }

  namespace Task {
    type Condition = 'checkin' | 'invite' | 'comment' | 'manual';

    interface Item {
      id: number;
      key: string;
      name: string;
      description: string;
      points: number;
      daily_limit: number;
      condition_type: Condition;
      condition_value: number;
      enabled: boolean;
      sort_order: number;
      created_at: string;
    }

    interface Payload {
      key?: string;
      name: string;
      description: string;
      points: number;
      daily_limit: number;
      condition_type: Condition;
      condition_value: number;
      enabled: boolean;
      sort_order: number;
    }
  }
}
