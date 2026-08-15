"use client";

import Link from "next/link";
import LoginForm from "@/src/components/auth/LoginForm";

export default function LoginPage() {
  return (
    <main className="min-h-screen bg-[#f0f2f5] flex items-center justify-center px-4">
      <div className="w-full max-w-md">

        {/* Logo / Brand */}
        <div className="text-center mb-8">
          <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-[#25D366] text-3xl shadow-md">
            💬
          </div>

          <h1 className="text-3xl font-bold text-gray-800">
            ChatFlow
          </h1>

          <p className="mt-2 text-gray-500">
            Connect. Chat. Stay connected.
          </p>
        </div>

        {/* Login Card */}
        <div className="rounded-2xl bg-white p-8 shadow-xl">

          <div className="mb-6">
            <h2 className="text-2xl font-semibold text-gray-800">
              Welcome back
            </h2>

            <p className="mt-1 text-sm text-gray-500">
              Login to continue to your chats
            </p>
          </div>

          <LoginForm />

          <div className="my-6 flex items-center gap-3">
            <div className="h-px flex-1 bg-gray-200" />

            <span className="text-xs text-gray-400">
              OR
            </span>

            <div className="h-px flex-1 bg-gray-200" />
          </div>

          <p className="text-center text-sm text-gray-500">
            Don't have an account?{" "}
            <Link
              href="/register"
              className="font-semibold text-[#128C7E] hover:underline"
            >
              Create account
            </Link>
          </p>
        </div>

        {/* Footer */}
        <p className="mt-6 text-center text-xs text-gray-400">
          Your messages are private and secure.
        </p>
      </div>
    </main>
  );
}