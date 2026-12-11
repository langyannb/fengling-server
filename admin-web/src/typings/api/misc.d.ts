declare namespace Api {
  namespace Misc {
    interface CrashReport {
      id: number;
      device: string;
      android_version: string;
      app_version: string;
      stack?: string | null;
      ip: string;
      created_at: string;
    }

    interface CrashList {
      items: CrashReport[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface HarmReport {
      id: number;
      app_id: number;
      app_name: string;
      content: string | null;
      contact: string;
      status: number;
      ip: string;
      created_at: string;
    }

    interface HarmList {
      items: HarmReport[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface UcStatus {
      logged_in: boolean;
      nickname: string;
      account: string;
      login_time: number;
      login_time_text: string;
      cookie_len: number;
    }

    interface UcQr {
      token: string;
      qr_url: string;
      expires_in: number;
    }

    interface UcQrPoll {
      state: 'waiting' | 'scanned' | 'ok';
      nickname?: string;
      msg?: string;
      uc_status?: number;
    }

    interface UcFile {
      name: string;
      size: number;
      size_mb: number;
      isdir: boolean;
      fid: string;
      fid_token: string;
      ext: string;
      updated: string;
      parent?: string;
    }

    interface UcSuggest {
      file: string;
      name: string;
      version: string;
      size_mb: number;
      kind: string;
      has_apk: boolean;
      images: string[];
      packages: string[];
    }

    interface UcResolve {
      share_key: string;
      stoken: string;
      files: UcFile[];
      suggest: UcSuggest;
    }

    interface UcImportPayload {
      url: string;
      pwd: string;
      name: string;
      category_id: number | null;
      version: string;
      package_name: string;
      description: string;
      icon: string;
    }

    interface Comment {
      id: number;
      app_id: number;
      app_name: string | null;
      user_id: number;
      username: string | null;
      nickname: string | null;
      rating: number | null;
      content: string;
      created_at: string;
    }

    interface CommentList {
      items: Comment[];
      total: number;
      page: number;
      pageSize: number;
    }

    interface VideoConfig {
      enabled: boolean;
      max_mb: number;
    }

    interface VideoMessage {
      id: number;
      source: 'group' | 'pm';
      target_id: number;
      user_id: number;
      video: string;
      video_duration: number;
      video_size: number;
      created_at: string;
      username: string | null;
      nickname: string | null;
    }

    interface VideoList {
      items: VideoMessage[];
      total: number;
      page: number;
      pageSize: number;
    }
  }
}
