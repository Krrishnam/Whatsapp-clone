"use client";

import { FormEvent, useState } from "react";
import { useRouter } from "next/navigation";

import { loginUser } from "@/src/services/auth.service";
import { useAuth } from "@/src/context/AuthContext";

export default function LoginForm() {
  const router = useRouter();
  const { login } = useAuth();

  const [email, setEmail] = useState("");
  const [password, setPassword] =
    useState("");

  const [loading, setLoading] =
    useState(false);

  const [error, setError] =
    useState("");

  const handleSubmit = async (
    e: FormEvent
  ) => {
    e.preventDefault();

    setError("");
    setLoading(true);

    try {
      const response = await loginUser({
        email,
        password,
      });

      login(
        response.token,
        response.user
      );

      router.push("/chat");
    } catch (error: any) {
      setError(
        error?.response?.data?.error ||
          "Login failed"
      );
    } finally {
      setLoading(false);
    }
  };

  return (
    <form
      onSubmit={handleSubmit}
      className="space-y-4"
    >
      {error && (
        <div className="rounded-lg bg-red-100 p-3 text-sm text-red-600">
          {error}
        </div>
      )}

      <input
        type="email"
        placeholder="Email"
        value={email}
        onChange={(e) =>
          setEmail(e.target.value)
        }
        required
        className="w-full rounded-xl border p-3 outline-none focus:border-green-500"
      />

      <input
        type="password"
        placeholder="Password"
        value={password}
        onChange={(e) =>
          setPassword(e.target.value)
        }
        required
        className="w-full rounded-xl border p-3 outline-none focus:border-green-500"
      />

      <button
        type="submit"
        disabled={loading}
        className="w-full rounded-xl bg-green-600 p-3 font-semibold text-white hover:bg-green-700 disabled:opacity-50"
      >
        {loading
          ? "Logging in..."
          : "Login"}
      </button>
    </form>
  );
}