import React, { useEffect, useState } from "react";
import {
  generateDPoPKeyPair,
  generateDPoPToken,
  storeDPoPKeyPair,
  retrieveDPoPKeyPair,
} from "../utils/dpop";
import type { DPoPKeyPair, DPoPToken } from "../types/dpop";

const Homepage: React.FC = () => {
  const [dpopKeyPair, setDpopKeyPair] = useState<DPoPKeyPair | null>(null);
  const [dpopToken, setDpopToken] = useState<DPoPToken | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    initializeDPoP();
  }, []);

  const initializeDPoP = async () => {
    try {
      setIsLoading(true);
      setError(null);

      // Try to retrieve existing key pair
      let keyPair = await retrieveDPoPKeyPair();

      // Generate new key pair if none exists
      if (!keyPair) {
        console.log("Generating new DPoP key pair...");
        keyPair = await generateDPoPKeyPair();
        storeDPoPKeyPair(keyPair);
      } else {
        console.log("Using existing DPoP key pair");
      }

      setDpopKeyPair(keyPair);

      // Generate sample DPoP token
      const token = await generateDPoPToken(
        keyPair,
        "POST",
        "https://api.example.com/token"
      );

      setDpopToken(token);
      console.log("DPoP Token generated:", token.token);
    } catch (err) {
      console.error("DPoP initialization failed:", err);
      setError(err instanceof Error ? err.message : "Unknown error occurred");
    } finally {
      setIsLoading(false);
    }
  };

  const regenerateToken = async () => {
    if (!dpopKeyPair) return;

    try {
      setError(null);
      const token = await generateDPoPToken(
        dpopKeyPair,
        "GET",
        "https://api.example.com/protected-resource"
      );
      setDpopToken(token);
      console.log("New DPoP Token generated:", token.token);
    } catch (err) {
      console.error("Token regeneration failed:", err);
      setError(
        err instanceof Error ? err.message : "Failed to regenerate token"
      );
    }
  };

  const clearKeyPair = () => {
    localStorage.removeItem("dpop-keypair");
    setDpopKeyPair(null);
    setDpopToken(null);
    setError(null);
    initializeDPoP();
  };

  return (
    <div
      style={{
        fontFamily: "system-ui, -apple-system, sans-serif",
        maxWidth: "1200px",
        margin: "0 auto",
        padding: "2rem",
        backgroundColor: "#f8f9fa",
        minHeight: "100vh",
      }}
    >
      {/* Header */}
      <div
        style={{
          textAlign: "center",
          marginBottom: "2rem",
          backgroundColor: "white",
          padding: "2rem",
          borderRadius: "12px",
          boxShadow: "0 2px 8px rgba(0,0,0,0.1)",
        }}
      >
        <h1
          style={{
            color: "#2c3e50",
            margin: "0 0 1rem 0",
            fontSize: "2.5rem",
          }}
        >
          🔐 Token POC
        </h1>
        <p
          style={{
            color: "#6c757d",
            fontSize: "1.1rem",
            margin: 0,
          }}
        >
          DPoP (Demonstration of Proof-of-Possession) Implementation
        </p>
      </div>

      {/* Status Section */}
      <div
        style={{
          backgroundColor: "white",
          padding: "2rem",
          borderRadius: "12px",
          boxShadow: "0 2px 8px rgba(0,0,0,0.1)",
          marginBottom: "2rem",
        }}
      >
        <h2
          style={{
            color: "#2c3e50",
            marginTop: 0,
            marginBottom: "1.5rem",
          }}
        >
          📊 DPoP Status
        </h2>

        {/* Loading State */}
        {isLoading && (
          <div
            style={{
              textAlign: "center",
              padding: "2rem",
              backgroundColor: "#e3f2fd",
              borderRadius: "8px",
              border: "2px solid #2196f3",
            }}
          >
            <p
              style={{
                fontSize: "1.1rem",
                color: "#1976d2",
                margin: 0,
              }}
            >
              🔄 Generating DPoP key pair and token...
            </p>
          </div>
        )}

        {/* Error State */}
        {error && (
          <div
            style={{
              backgroundColor: "#ffebee",
              border: "2px solid #f44336",
              borderRadius: "8px",
              padding: "1.5rem",
              marginBottom: "1rem",
            }}
          >
            <p
              style={{
                color: "#d32f2f",
                margin: "0 0 1rem 0",
                fontWeight: "bold",
              }}
            >
              ❌ Error: {error}
            </p>
            <button
              onClick={initializeDPoP}
              style={{
                backgroundColor: "#f44336",
                color: "white",
                border: "none",
                padding: "0.5rem 1rem",
                borderRadius: "6px",
                cursor: "pointer",
                fontSize: "0.9rem",
              }}
            >
              Retry
            </button>
          </div>
        )}

        {/* Success State */}
        {!isLoading && !error && dpopKeyPair && dpopToken && (
          <div>
            {/* Success indicators */}
            <div
              style={{
                backgroundColor: "#e8f5e8",
                border: "2px solid #4caf50",
                borderRadius: "8px",
                padding: "1rem",
                marginBottom: "2rem",
              }}
            >
              <p
                style={{
                  color: "#2e7d32",
                  margin: "0.5rem 0",
                  fontSize: "1rem",
                }}
              >
                ✅ DPoP Key Pair Generated Successfully
              </p>
              <p
                style={{
                  color: "#2e7d32",
                  margin: "0.5rem 0",
                  fontSize: "1rem",
                }}
              >
                ✅ DPoP Token Generated Successfully
              </p>
            </div>

            {/* Action buttons */}
            <div
              style={{
                display: "flex",
                gap: "1rem",
                marginBottom: "2rem",
                flexWrap: "wrap",
              }}
            >
              <button
                onClick={regenerateToken}
                style={{
                  backgroundColor: "#2196f3",
                  color: "white",
                  border: "none",
                  padding: "0.75rem 1.5rem",
                  borderRadius: "6px",
                  cursor: "pointer",
                  fontSize: "1rem",
                  fontWeight: "500",
                }}
              >
                🔄 Generate New Token
              </button>
              <button
                onClick={clearKeyPair}
                style={{
                  backgroundColor: "#ff9800",
                  color: "white",
                  border: "none",
                  padding: "0.75rem 1.5rem",
                  borderRadius: "6px",
                  cursor: "pointer",
                  fontSize: "1rem",
                  fontWeight: "500",
                }}
              >
                🗑️ Clear & Regenerate Keys
              </button>
            </div>

            {/* Public Key Display */}
            <div style={{ marginBottom: "2rem" }}>
              <h3
                style={{
                  color: "#2c3e50",
                  marginBottom: "1rem",
                }}
              >
                🔑 Public Key (JWK Format)
              </h3>
              <pre
                style={{
                  backgroundColor: "#f8f9fa",
                  border: "1px solid #dee2e6",
                  borderRadius: "6px",
                  padding: "1rem",
                  fontSize: "0.85rem",
                  overflow: "auto",
                  maxHeight: "200px",
                  lineHeight: "1.4",
                }}
              >
                {JSON.stringify(dpopKeyPair.publicKeyJwk, null, 2)}
              </pre>
            </div>

            {/* Token Display */}
            <div style={{ marginBottom: "2rem" }}>
              <h3
                style={{
                  color: "#2c3e50",
                  marginBottom: "1rem",
                }}
              >
                🎫 DPoP JWT Token
              </h3>
              <div
                style={{
                  backgroundColor: "#f8f9fa",
                  border: "1px solid #dee2e6",
                  borderRadius: "6px",
                  padding: "1rem",
                  fontSize: "0.75rem",
                  fontFamily: "monospace",
                  wordBreak: "break-all",
                  lineHeight: "1.4",
                  maxHeight: "150px",
                  overflow: "auto",
                }}
              >
                {dpopToken.token}
              </div>
            </div>

            {/* Payload Display */}
            <div>
              <h3
                style={{
                  color: "#2c3e50",
                  marginBottom: "1rem",
                }}
              >
                📋 Token Payload
              </h3>
              <pre
                style={{
                  backgroundColor: "#f8f9fa",
                  border: "1px solid #dee2e6",
                  borderRadius: "6px",
                  padding: "1rem",
                  fontSize: "0.85rem",
                  overflow: "auto",
                  maxHeight: "200px",
                  lineHeight: "1.4",
                }}
              >
                {JSON.stringify(dpopToken.payload, null, 2)}
              </pre>
            </div>
          </div>
        )}
      </div>

      {/* Info Section */}
      <div
        style={{
          backgroundColor: "white",
          padding: "2rem",
          borderRadius: "12px",
          boxShadow: "0 2px 8px rgba(0,0,0,0.1)",
        }}
      >
        <h3
          style={{
            color: "#2c3e50",
            marginTop: 0,
            marginBottom: "1rem",
          }}
        >
          📚 About DPoP
        </h3>
        <p
          style={{
            color: "#6c757d",
            lineHeight: "1.6",
            margin: 0,
          }}
        >
          DPoP (Demonstration of Proof-of-Possession) is a security mechanism
          that binds OAuth 2.0 access tokens to a cryptographic key pair. This
          prevents token theft and replay attacks by requiring proof of
          possession of the private key when using the access token.
        </p>
      </div>
    </div>
  );
};

export default Homepage;
