"use client";

import Sidebar from "./Sidebar";
import ChatWindow from "./ChatWindow";

export default function ChatLayout() {
  return (
    <main className="flex h-screen w-full overflow-hidden bg-[#f0f2f5]">
      {/* Left Sidebar */}
      <aside className="w-full border-r border-gray-200 bg-white md:w-[380px] lg:w-[420px]">
        <Sidebar />
      </aside>

      {/* Chat Area */}
      <section className="hidden flex-1 md:flex">
        <ChatWindow />
      </section>
    </main>
  );
}