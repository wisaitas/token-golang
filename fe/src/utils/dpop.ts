import { SignJWT, base64url } from "jose";
import type { DPoPKeyPair, DPoPToken, DPoPPayload } from "../types/dpop";

// Generate RSA key pair for DPoP
export const generateDPoPKeyPair = async (): Promise<DPoPKeyPair> => {
  try {
    // Generate RSA key pair using Web Crypto API
    const keyPair = await window.crypto.subtle.generateKey(
      {
        name: "RSA-PSS",
        modulusLength: 2048,
        publicExponent: new Uint8Array([1, 0, 1]),
        hash: "SHA-256",
      },
      true, // extractable
      ["sign", "verify"]
    );

    // Export public key to JWK format
    const publicKeyJwk = await window.crypto.subtle.exportKey(
      "jwk",
      keyPair.publicKey
    );

    // Export private key for signing
    const privateKeyPkcs8 = await window.crypto.subtle.exportKey(
      "pkcs8",
      keyPair.privateKey
    );

    return {
      publicKey: keyPair.publicKey,
      privateKey: keyPair.privateKey,
      publicKeyJwk,
      privateKeyPkcs8: Array.from(new Uint8Array(privateKeyPkcs8)),
    };
  } catch (error) {
    console.error("Failed to generate DPoP key pair:", error);
    throw new Error("DPoP key generation failed");
  }
};

// Generate DPoP JWT token using jose
export const generateDPoPToken = async (
  keyPair: DPoPKeyPair,
  httpMethod: string,
  httpUri: string,
  accessToken?: string
): Promise<DPoPToken> => {
  try {
    const now = Math.floor(Date.now() / 1000);

    // Create DPoP payload
    const payload: DPoPPayload = {
      jti: generateJti(), // Unique identifier
      htm: httpMethod.toUpperCase(), // HTTP method
      htu: httpUri, // HTTP URI
      iat: now, // Issued at
      exp: now + 300, // Expires in 5 minutes
    };

    // Add access token hash if provided
    if (accessToken) {
      payload.ath = await generateAccessTokenHash(accessToken);
    }

    // Ensure we have the required JWK properties for jose
    const jwkForJose = {
      kty: keyPair.publicKeyJwk.kty!,
      n: keyPair.publicKeyJwk.n!,
      e: keyPair.publicKeyJwk.e!,
      alg: keyPair.publicKeyJwk.alg || "PS256",
      use: keyPair.publicKeyJwk.use || "sig",
    };

    // Create DPoP header
    const header = {
      typ: "dpop+jwt",
      alg: "PS256", // RSA-PSS with SHA-256
      jwk: jwkForJose,
    };

    // Create JWT using jose
    const jwt = await new SignJWT(payload)
      .setProtectedHeader({
        typ: "dpop+jwt",
        alg: "PS256",
        jwk: jwkForJose,
      })
      .sign(keyPair.privateKey);

    return {
      token: jwt,
      payload,
      header,
    };
  } catch (error) {
    console.error("Failed to generate DPoP token:", error);
    throw new Error("DPoP token generation failed");
  }
};

// Generate unique JWT ID
const generateJti = (): string => {
  return window.crypto.getRandomValues(new Uint32Array(4)).join("-");
};

// Generate access token hash (ath claim)
const generateAccessTokenHash = async (
  accessToken: string
): Promise<string> => {
  const encoder = new TextEncoder();
  const data = encoder.encode(accessToken);
  const hashBuffer = await window.crypto.subtle.digest("SHA-256", data);
  const hashArray = new Uint8Array(hashBuffer);

  // Convert to base64url using jose utility
  return base64url.encode(hashArray);
};

// Store DPoP key pair in localStorage (for demo purposes)
export const storeDPoPKeyPair = (keyPair: DPoPKeyPair): void => {
  try {
    const storableKeyPair = {
      publicKeyJwk: keyPair.publicKeyJwk,
      privateKeyPkcs8: keyPair.privateKeyPkcs8,
    };
    localStorage.setItem("dpop-keypair", JSON.stringify(storableKeyPair));
    console.log("DPoP key pair stored successfully");
  } catch (error) {
    console.error("Failed to store DPoP key pair:", error);
  }
};

// Retrieve DPoP key pair from localStorage
export const retrieveDPoPKeyPair = async (): Promise<DPoPKeyPair | null> => {
  try {
    const stored = localStorage.getItem("dpop-keypair");
    if (!stored) return null;

    const { publicKeyJwk, privateKeyPkcs8 } = JSON.parse(stored);

    // Import keys back to CryptoKey format
    const publicKey = await window.crypto.subtle.importKey(
      "jwk",
      publicKeyJwk,
      { name: "RSA-PSS", hash: "SHA-256" },
      true,
      ["verify"]
    );

    const privateKey = await window.crypto.subtle.importKey(
      "pkcs8",
      new Uint8Array(privateKeyPkcs8),
      { name: "RSA-PSS", hash: "SHA-256" },
      true,
      ["sign"]
    );

    return {
      publicKey,
      privateKey,
      publicKeyJwk,
      privateKeyPkcs8,
    };
  } catch (error) {
    console.error("Failed to retrieve DPoP key pair:", error);
    return null;
  }
};
