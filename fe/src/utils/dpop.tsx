// DPoP (Demonstration of Proof-of-Possession) utilities
import { importJWK, SignJWT } from "jose";

export interface DPoPKeyPair {
  privateKey: CryptoKey;
  publicKey: CryptoKey;
  publicKeyJWK: any;
}

export interface DPoPProof {
  jwt: string;
  jti: string;
}

// IndexedDB management for DPoP keys
class DPoPKeyStore {
  private dbName = "dpop_keystore";
  private storeName = "keypairs";
  private version = 1;

  async openDB(): Promise<IDBDatabase> {
    return new Promise((resolve, reject) => {
      const request = indexedDB.open(this.dbName, this.version);

      request.onerror = () => reject(request.error);
      request.onsuccess = () => resolve(request.result);

      request.onupgradeneeded = (event) => {
        const db = (event.target as IDBOpenDBRequest).result;
        if (!db.objectStoreNames.contains(this.storeName)) {
          db.createObjectStore(this.storeName, { keyPath: "id" });
        }
      };
    });
  }

  async storeKeyPair(keyPair: DPoPKeyPair): Promise<void> {
    const db = await this.openDB();
    const transaction = db.transaction([this.storeName], "readwrite");
    const store = transaction.objectStore(this.storeName);

    const keyData = {
      id: "dpop_current",
      privateKey: keyPair.privateKey,
      publicKey: keyPair.publicKey,
      publicKeyJWK: keyPair.publicKeyJWK,
      createdAt: Date.now(),
    };

    return new Promise((resolve, reject) => {
      const request = store.put(keyData);
      request.onerror = () => reject(request.error);
      request.onsuccess = () => resolve();
    });
  }

  async getKeyPair(): Promise<DPoPKeyPair | null> {
    const db = await this.openDB();
    const transaction = db.transaction([this.storeName], "readonly");
    const store = transaction.objectStore(this.storeName);

    return new Promise((resolve, reject) => {
      const request = store.get("dpop_current");
      request.onerror = () => reject(request.error);
      request.onsuccess = () => {
        if (request.result) {
          resolve({
            privateKey: request.result.privateKey,
            publicKey: request.result.publicKey,
            publicKeyJWK: request.result.publicKeyJWK,
          });
        } else {
          resolve(null);
        }
      };
    });
  }

  async clearKeyPair(): Promise<void> {
    const db = await this.openDB();
    const transaction = db.transaction([this.storeName], "readwrite");
    const store = transaction.objectStore(this.storeName);

    return new Promise((resolve, reject) => {
      const request = store.delete("dpop_current");
      request.onerror = () => reject(request.error);
      request.onsuccess = () => resolve();
    });
  }
}

// DPoP Manager class
export class DPoPManager {
  private keyStore = new DPoPKeyStore();
  private currentKeyPair: DPoPKeyPair | null = null;

  // Generate RSA key pair for DPoP
  async generateKeyPair(): Promise<DPoPKeyPair> {
    const keyPair = await window.crypto.subtle.generateKey(
      {
        name: "RSASSA-PKCS1-v1_5",
        modulusLength: 2048,
        publicExponent: new Uint8Array([1, 0, 1]),
        hash: "SHA-256",
      },
      true, // extractable for JWT signing
      ["sign", "verify"]
    );

    // Export public key as JWK for DPoP proof
    const publicKeyJWK = await window.crypto.subtle.exportKey(
      "jwk",
      keyPair.publicKey
    );

    // Remove private key material from JWK
    delete publicKeyJWK.d;
    delete publicKeyJWK.p;
    delete publicKeyJWK.q;
    delete publicKeyJWK.dp;
    delete publicKeyJWK.dq;
    delete publicKeyJWK.qi;

    const dpopKeyPair: DPoPKeyPair = {
      privateKey: keyPair.privateKey,
      publicKey: keyPair.publicKey,
      publicKeyJWK,
    };

    // Store in IndexedDB
    await this.keyStore.storeKeyPair(dpopKeyPair);
    this.currentKeyPair = dpopKeyPair;

    return dpopKeyPair;
  }

  // Get existing key pair or generate new one
  async getOrCreateKeyPair(): Promise<DPoPKeyPair> {
    if (this.currentKeyPair) {
      return this.currentKeyPair;
    }

    let keyPair = await this.keyStore.getKeyPair();
    if (!keyPair) {
      keyPair = await this.generateKeyPair();
    }

    this.currentKeyPair = keyPair;
    return keyPair;
  }

  // Create DPoP proof
  async createDPoPProof(
    httpMethod: string,
    httpUri: string,
    accessToken?: string
  ): Promise<DPoPProof> {
    const keyPair = await this.getOrCreateKeyPair();
    const jti = crypto.randomUUID();
    const iat = Math.floor(Date.now() / 1000);

    // Create DPoP JWT claims
    const claims: any = {
      jti,
      htm: httpMethod.toUpperCase(),
      htu: httpUri,
      iat,
    };

    // If access token is provided, add its hash
    if (accessToken) {
      const encoder = new TextEncoder();
      const data = encoder.encode(accessToken);
      const hashBuffer = await window.crypto.subtle.digest("SHA-256", data);
      const hashArray = Array.from(new Uint8Array(hashBuffer));
      const hashHex = hashArray
        .map((b) => b.toString(16).padStart(2, "0"))
        .join("");
      claims.ath = hashHex;
    }

    // Export private key for signing (using jose library)
    const privateKeyJWK = await window.crypto.subtle.exportKey(
      "jwk",
      keyPair.privateKey
    );

    // Ensure required properties exist and cast to JWK type
    if (!privateKeyJWK.kty || !privateKeyJWK.n || !privateKeyJWK.e) {
      throw new Error("Invalid private key JWK: missing required properties");
    }

    const signingKey = await importJWK(
      {
        kty: privateKeyJWK.kty,
        n: privateKeyJWK.n,
        e: privateKeyJWK.e,
        d: privateKeyJWK.d,
        p: privateKeyJWK.p,
        q: privateKeyJWK.q,
        dp: privateKeyJWK.dp,
        dq: privateKeyJWK.dq,
        qi: privateKeyJWK.qi,
        alg: "RS256",
      },
      "RS256"
    );

    // Create and sign JWT
    const jwt = await new SignJWT(claims)
      .setProtectedHeader({
        alg: "RS256",
        typ: "dpop+jwt",
        jwk: keyPair.publicKeyJWK,
      })
      .sign(signingKey);

    return { jwt, jti };
  }

  // Clear stored keys (for logout)
  async clearKeys(): Promise<void> {
    await this.keyStore.clearKeyPair();
    this.currentKeyPair = null;
  }
}

// Create singleton instance
export const dpopManager = new DPoPManager();

// Utility function to create HTTP client with DPoP support
export async function createDPoPRequest(
  url: string,
  options: RequestInit = {},
  accessToken?: string
): Promise<Response> {
  const method = options.method || "GET";
  const dpopProof = await dpopManager.createDPoPProof(method, url, accessToken);

  const headers = new Headers(options.headers);
  headers.set("DPoP", dpopProof.jwt);

  if (accessToken) {
    headers.set("Authorization", `DPoP ${accessToken}`);
  }

  return fetch(url, {
    ...options,
    headers,
  });
}
