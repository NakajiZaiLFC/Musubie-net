export type ApplicationStatus =
  | 'received'
  | 'under_review'
  | 'pending_lottery'
  | 'won'
  | 'lost'
  | 'notified'
  | 'shipped';

export interface Application {
  id: string;
  campaign_id: string;
  organization_id: string;
  is_duplicate: boolean;
  is_past_winner_excluded: boolean;
  is_blacklisted: boolean;
  status: ApplicationStatus;
  duplicate_reason?: string;
  exclusion_reason?: string;
  applied_at: string;
  reviewed_at?: string;
  lottery_at?: string;
}

export interface Organization {
  id: string;
  name: string;
  representative_name: string;
  email: string;
  phone?: string;
  address?: string;
  prefecture: string;
  created_at: string;
  updated_at: string;
}

export interface ApplicationWithOrganization extends Application {
  organization: Organization;
}

export interface LotteryResult {
  winners: Application[];
  losers: Application[];
  statistics: Record<string, number>;
  total_count: number;
  timestamp: string;
}
