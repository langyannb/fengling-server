declare namespace Api {
  namespace Settings {
    interface Site {
      site_name: string;
      site_logo: string;
      site_url: string;
      icp: string;
      footer_text: string;
      contact_email: string;
      min_app_version: string;
      maintenance_message: string;
    }

    interface Register {
      enabled: boolean;
      require_email: boolean;
      require_captcha: boolean;
      invite_policy: 'none' | 'optional' | 'required';
      default_role: 'user' | 'admin';
      username_min: number;
      username_max: number;
      password_min: number;
    }

    interface Mail {
      enabled: boolean;
      host: string;
      port: number;
      secure: string;
      username: string;
      password: string;
      from_address: string;
      from_name: string;
    }

    interface Security {
      captcha_enabled: boolean;
      login_max_attempts: number;
      login_lock_seconds: number;
      send_code_interval: number;
      send_code_daily: number;
      send_code_ip_hourly: number;
      email_code_ttl_minutes: number;
      captcha_ttl_seconds: number;
    }

    interface Points {
      checkin_enabled: boolean;
      checkin_base: number;
      checkin_streak_bonus: number;
      checkin_max_bonus: number;
      invite_inviter: number;
      invite_invitee: number;
      invite_ip_limit: number;
      invite_daily_cap: number;
      invite_bind_days: number;
      signup_quota: number;
      per_yuan: number;
    }

    interface Payment {
      enabled: boolean;
      mode: 'api' | 'submit';
      pid: string;
      key: string;
      gateway: string;
      methods: string;
      notify_url: string;
      return_url: string;
      allow_custom_amount: boolean;
      min_amount_cents: number;
      max_amount_cents: number;
    }

    interface Upload {
      image_max_mb: number;
      image_max_width: number;
      image_quality: number;
      apk_max_mb: number;
      video_max_mb: number;
      video_total_mb: number;
      video_keep_days: number;
      video_max_duration: number;
    }

    interface Feature {
      video_enabled: boolean;
      comments_enabled: boolean;
      comments_need_review: boolean;
      lottery_enabled: boolean;
      social_enabled: boolean;
      harm_report_enabled: boolean;
      download_requires_login: boolean;
    }

    interface Content {
      comment_max_length: number;
      chat_max_length: number;
      nickname_max: number;
      bio_max: number;
      group_name_max: number;
      group_desc_max: number;
      group_notice_max: number;
      notice_max: number;
      tag_max: number;
    }

    interface Links {
      qq_group: string;
      qq_channel: string;
      qq_url: string;
      website: string;
      github: string;
      feedback: string;
      donate: string;
      banner_text: string;
      banner_sub: string;
      app_name: string;
      intro: string;
    }

    interface Data {
      site: Site;
      register: Register;
      mail: Mail;
      security: Security;
      points: Points;
      payment: Payment;
      upload: Upload;
      content: Content;
      feature: Feature;
      links: Links;
      _meta: { mail_password_configured: boolean; payment_key_configured: boolean };
    }
  }
}
