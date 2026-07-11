import React from "react";

interface AwaitingLogsCardProps {
  title?: string;
  description?: string;
  isLive?: boolean;
}

export const AwaitingLogsCard: React.FC<AwaitingLogsCardProps> = ({
  title = "Awaiting logs",
  description = "Logs will appear here once the application starts emitting output.",
  isLive = false,
}) => {
  return (
    <div className="flex w-full items-center justify-center py-16">
      <div className="flex max-w-md flex-col items-center gap-3 rounded-xl border border-dashed border-gray-300 bg-gray-50 px-6 py-8 text-center">
        {/* Icon */}
        <div className="flex h-12 w-12 items-center justify-center rounded-full bg-indigo-100 text-indigo-600">
          ⏳
        </div>

        {/* Title */}
        <h3 className="text-sm font-semibold text-gray-900">
          {title}
        </h3>

        {/* Description */}
        <p className="text-sm text-gray-500">
          {description}
        </p>

        {/* Live hint */}
        {isLive && (
          <div className="mt-2 flex items-center gap-2 text-xs text-gray-500">
            <span className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-green-400 opacity-75" />
              <span className="relative inline-flex h-2 w-2 rounded-full bg-green-500" />
            </span>
            Waiting for new log entries…
          </div>
        )}
      </div>
    </div>
  );
};
