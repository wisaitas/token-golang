export interface DPoPTokenResponse {
  access_token: string;
  refresh_token: string;
  token_type: "DPoP";
  expires_in?: number;
  status_code: number;
}

export interface DPoPError {
  error: string;
  error_description: string;
  status_code: number;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  password: string;
}
