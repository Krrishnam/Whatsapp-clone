export interface User {
  id: string;
  name: string;
  email: string;
  profile_picture?: string;
  is_online?: boolean;
  last_seen?: string;
}