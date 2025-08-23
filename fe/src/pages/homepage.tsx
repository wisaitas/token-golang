import { useState, useEffect } from "react";
import { dpopManager, createDPoPRequest } from "../utils/dpop";
import type {
  DPoPTokenResponse,
  LoginRequest,
  RegisterRequest,
} from "../types/dpop";

const Homepage = () => {
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [tokens, setTokens] = useState<{
    accessToken: string;
    refreshToken: string;
  } | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Form states
  const [loginForm, setLoginForm] = useState<LoginRequest>({
    username: "",
    password: "",
  });
  const [registerForm, setRegisterForm] = useState<RegisterRequest>({
    username: "",
    password: "",
  });
  const [activeTab, setActiveTab] = useState<"login" | "register">("login");

  useEffect(() => {
    // Initialize DPoP key pair on component mount
    initializeDPoP();
  }, []);

  const initializeDPoP = async () => {
    try {
      await dpopManager.getOrCreateKeyPair();
      console.log("DPoP key pair initialized");
    } catch (error) {
      console.error("Failed to initialize DPoP:", error);
      setError("Failed to initialize secure connection");
    }
  };

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      const response = await createDPoPRequest(
        "http://localhost:8080/api/v1/auth/login",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify(loginForm),
        }
      );

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Login failed");
      }

      const data: DPoPTokenResponse = await response.json();

      setTokens({
        accessToken: data.access_token,
        refreshToken: data.refresh_token,
      });
      setIsLoggedIn(true);
      setLoginForm({ username: "", password: "" });
    } catch (error) {
      setError(error instanceof Error ? error.message : "Login failed");
    } finally {
      setIsLoading(false);
    }
  };

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setIsLoading(true);
    setError(null);

    try {
      const response = await createDPoPRequest(
        "http://localhost:8080/api/v1/auth/register",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify(registerForm),
        }
      );

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Registration failed");
      }

      setRegisterForm({ username: "", password: "" });
      setActiveTab("login");
      setError(null);
    } catch (error) {
      setError(error instanceof Error ? error.message : "Registration failed");
    } finally {
      setIsLoading(false);
    }
  };

  const handleLogout = async () => {
    await dpopManager.clearKeys();
    setTokens(null);
    setIsLoggedIn(false);
    setError(null);
  };

  const testProtectedRequest = async () => {
    if (!tokens) return;

    try {
      setIsLoading(true);
      const response = await createDPoPRequest(
        "http://localhost:8080/api/v1/protected/test",
        {
          method: "GET",
        },
        tokens.accessToken
      );

      if (!response.ok) {
        throw new Error("Protected request failed");
      }

      const data = await response.json();
      console.log("Protected endpoint response:", data);
    } catch (error) {
      setError(
        error instanceof Error ? error.message : "Protected request failed"
      );
    } finally {
      setIsLoading(false);
    }
  };

  if (isLoggedIn && tokens) {
    return (
      <div className="min-h-screen bg-gray-100 py-12 px-4">
        <div className="max-w-md mx-auto bg-white rounded-lg shadow-md p-6">
          <h1 className="text-2xl font-bold text-center mb-6 text-green-600">
            Welcome!
          </h1>

          <div className="space-y-4">
            <div className="p-4 bg-green-50 rounded-lg">
              <h3 className="font-semibold text-green-800">
                DPoP Authentication Active
              </h3>
              <p className="text-sm text-green-600 mt-1">
                Your session is protected with Demonstration of
                Proof-of-Possession
              </p>
            </div>

            <button
              onClick={testProtectedRequest}
              disabled={isLoading}
              className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:opacity-50"
            >
              {isLoading ? "Testing..." : "Test Protected Endpoint"}
            </button>

            <button
              onClick={handleLogout}
              className="w-full bg-red-600 text-white py-2 px-4 rounded-md hover:bg-red-700"
            >
              Logout
            </button>
          </div>

          {error && (
            <div className="mt-4 p-3 bg-red-50 border-l-4 border-red-400 text-red-700">
              {error}
            </div>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-100 py-12 px-4">
      <div className="max-w-md mx-auto bg-white rounded-lg shadow-md p-6">
        <h1 className="text-2xl font-bold text-center mb-6">
          DPoP Authentication Demo
        </h1>

        {/* Tab Navigation */}
        <div className="flex mb-6 bg-gray-200 rounded-lg p-1">
          <button
            onClick={() => setActiveTab("login")}
            className={`flex-1 py-2 px-4 rounded-md font-medium ${
              activeTab === "login"
                ? "bg-white text-blue-600 shadow-sm"
                : "text-gray-600 hover:text-gray-800"
            }`}
          >
            Login
          </button>
          <button
            onClick={() => setActiveTab("register")}
            className={`flex-1 py-2 px-4 rounded-md font-medium ${
              activeTab === "register"
                ? "bg-white text-blue-600 shadow-sm"
                : "text-gray-600 hover:text-gray-800"
            }`}
          >
            Register
          </button>
        </div>

        {/* Login Form */}
        {activeTab === "login" && (
          <form onSubmit={handleLogin} className="space-y-4">
            <div>
              <label
                htmlFor="login-username"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Username
              </label>
              <input
                id="login-username"
                type="text"
                value={loginForm.username}
                onChange={(e) =>
                  setLoginForm({ ...loginForm, username: e.target.value })
                }
                required
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label
                htmlFor="login-password"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Password
              </label>
              <input
                id="login-password"
                type="password"
                value={loginForm.password}
                onChange={(e) =>
                  setLoginForm({ ...loginForm, password: e.target.value })
                }
                required
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <button
              type="submit"
              disabled={isLoading}
              className="w-full bg-blue-600 text-white py-2 px-4 rounded-md hover:bg-blue-700 disabled:opacity-50"
            >
              {isLoading ? "Logging in..." : "Login with DPoP"}
            </button>
          </form>
        )}

        {/* Register Form */}
        {activeTab === "register" && (
          <form onSubmit={handleRegister} className="space-y-4">
            <div>
              <label
                htmlFor="register-username"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Username
              </label>
              <input
                id="register-username"
                type="text"
                value={registerForm.username}
                onChange={(e) =>
                  setRegisterForm({ ...registerForm, username: e.target.value })
                }
                required
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <div>
              <label
                htmlFor="register-password"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Password
              </label>
              <input
                id="register-password"
                type="password"
                value={registerForm.password}
                onChange={(e) =>
                  setRegisterForm({ ...registerForm, password: e.target.value })
                }
                required
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>
            <button
              type="submit"
              disabled={isLoading}
              className="w-full bg-green-600 text-white py-2 px-4 rounded-md hover:bg-green-700 disabled:opacity-50"
            >
              {isLoading ? "Registering..." : "Register"}
            </button>
          </form>
        )}

        {error && (
          <div className="mt-4 p-3 bg-red-50 border-l-4 border-red-400 text-red-700">
            {error}
          </div>
        )}

        <div className="mt-6 p-4 bg-blue-50 rounded-lg">
          <h3 className="font-semibold text-blue-800">
            🔒 DPoP Security Features
          </h3>
          <ul className="text-sm text-blue-600 mt-2 space-y-1">
            <li>• RSA key pair generated locally</li>
            <li>• Private key stored non-extractable in IndexedDB</li>
            <li>• Each request includes cryptographic proof</li>
            <li>• Prevents token theft and replay attacks</li>
          </ul>
        </div>
      </div>
    </div>
  );
};

export default Homepage;
