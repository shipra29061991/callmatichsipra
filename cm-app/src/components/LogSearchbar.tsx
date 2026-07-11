import React, { useEffect, useRef, useState } from "react";
import { getLabelKeys, getLabelValues } from "../lib/logs";
import TimeRangePicker from "./TimeRangePicker";
import type { TimeRange } from "../models/logs";
import SearchBar from "./NewLogBar";

// export type TimeRange =
//   | "1m"
//   | "5m"
//   | "10m"
//   | "1h"
//   | "4h"
//   | "24h"
//   | "2d"
//   | "7d"
//   | "14d"
//   | "30d"
//   | "custom";

const TIME_OPTIONS: { label: string; value: string }[] = [
  { label: "Live tail", value: "10m" },
  { label: "Last hour", value: "1h" },
  { label: "Last 4 hours", value: "4h" },
  { label: "Last 24 hours", value: "24h" },
  { label: "Last 2 days", value: "2d" },
  { label: "Last 7 days", value: "7d" },
  { label: "Last 14 days", value: "14d" },
  { label: "Last 30 days", value: "30d" },
  { label: "Custom", value: "custom" },
];



type Suggestion = {
  key: string;
  description: string;
};

const SUGGESTIONS: Suggestion[] = [
  {
    key: "and",
    description: "Requires both arguments to be true",
  },
  {
    key: "or",
    description: "Requires one or more arguments to be true",
  },
];

interface LogSearchBarProps {
  value?: string;
  timeRange?: TimeRange;
  timezone?: string;
  onSearchChange: (value: string) => void;
  onTimeRangeChange?: (range: TimeRange) => void;
}

export const LogSearchBar: React.FC<LogSearchBarProps> = ({
  value,
  timeRange,
  timezone = "GMT+5:30",
  onSearchChange,
  onTimeRangeChange,
}) => {
  // const ref = useRef<HTMLDivElement>(null);
  const searchBarRef = useRef<HTMLDivElement>(null)

  // useEffect(() => {
  //   const handler = (e: MouseEvent) => {
  //     if (ref.current && !ref.current.contains(e.target as Node)) {
  //       setTimeOpen(false);
  //     }
  //   };
  //   document.addEventListener("mousedown", handler);
  //   return () => document.removeEv                                                                                              entListener("mousedown", handler);
  // }, []);

  // Fetch label keys on init and prepare display names.
  return (
    <div className="flex w-full items-center justify-center gap-3 border-b border-gray-200 p-2">
      {/* Search */}
      <div className="flex-1 p-3">
        {/* <SearchBar>
          
        </SearchBar> */}
        <div className="relative" ref={searchBarRef}>
          <div className="flex items-center bg-white border border-gray-300 rounded-md px-3 py-2 shadow-sm focus-within:ring-2 focus-within:ring-blue-500">
            <svg
              className="w-4 h-4 text-gray-400 mr-2"
              fill="none"
              stroke="currentColor"
              strokeWidth={2}
              viewBox="0 0 24 24"
            >
              <circle cx="11" cy="11" r="8" />
              <line x1="21" y1="21" x2="16.65" y2="16.65" />
            </svg>

            <input
              value={value}
              onChange={(e) => {
                onSearchChange(e.target.value);
              }}
              placeholder='labels.app.kubernetes.io/cm-log.keyword : "value"'
              className="flex-1 outline-none text-sm text-gray-800 placeholder-gray-400"
            />
            {value && (
              <button
                onClick={() => onSearchChange("")}
                className="ml-2 text-gray-400 hover:text-gray-600"
              >
                ✕
              </button>
            )}
          </div>
        </div>
        
      </div>
      {/* Time range */}
      <div className="p-3 mr-4">
         <TimeRangePicker
          timeRange={timeRange}
          onChange={onTimeRangeChange}
         >
         </TimeRangePicker>      
      </div>
    </div>
  );
};
