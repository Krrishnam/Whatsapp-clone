"use client";

export default function TypingIndicator() {
  return (
    <div className="bg-[#efeae2] px-5 pb-2">
      <div className="inline-flex items-center gap-1 rounded-full bg-white px-3 py-2 shadow-sm">
        <span className="text-xs text-gray-500">
          typing
        </span>

        <span className="flex gap-1">
          <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-gray-400 [animation-delay:-0.3s]" />

          <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-gray-400 [animation-delay:-0.15s]" />

          <span className="h-1.5 w-1.5 animate-bounce rounded-full bg-gray-400" />
        </span>
      </div>
    </div>
  );
}