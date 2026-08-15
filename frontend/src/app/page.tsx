"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

import { useAuth } from "@/src/context/AuthContext";

export default function HomePage() {
  const router = useRouter();

  const {
    isAuthenticated,
    loading,
  } = useAuth();

  useEffect(() => {
    if (loading) return;

    if (isAuthenticated) {
      router.replace("/chat");
    } else {
      router.replace("/login");
    }
  }, [
    loading,
    isAuthenticated,
    router,
  ]);

  return (
    <main className="flex min-h-screen items-center justify-center bg-[#f0f2f5]">
      <div className="text-center">
        <div className="mb-4 text-6xl">
          💬
        </div>

        <h1 className="text-2xl font-bold text-gray-800">
          ChatFlow
        </h1>

        <p className="mt-2 text-sm text-gray-500">
          Loading...
        </p>
      </div>
    </main>
  );
}