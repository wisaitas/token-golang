// DPoP related types
export interface DPoPKeyPair {
  publicKey: CryptoKey;
  privateKey: CryptoKey;
  publicKeyJwk: JsonWebKey;
  privateKeyPkcs8: number[];
}

// Extended DPoP payload that's compatible with jose JWTPayload
export interface DPoPPayload {
  jti: string; // JWT ID
  htm: string; // HTTP method
  htu: string; // HTTP URI
  iat: number; // Issued at
  exp: number; // Expires at
  ath?: string; // Access token hash (optional)
  // Add index signature to make it compatible with JWTPayload
  [key: string]: any;
}

export interface DPoPHeader {
  typ: string; // 'dpop+jwt'
  alg: string; // Signing algorithm
  jwk: JsonWebKey; // Public key
}

export interface DPoPToken {
  token: string; // The actual JWT token
  payload: DPoPPayload;
  header: DPoPHeader;
}

// Token related types
export interface TokenResponse {
  access_token: string;
  token_type: string;
  expires_in: number;
  refresh_token?: string;
  scope?: string;
}

export interface DPoPTokenRequest {
  httpMethod: string;
  httpUri: string;
  accessToken?: string;
}
