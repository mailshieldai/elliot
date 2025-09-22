"use client";

import { useState, useEffect, useCallback } from "react";

import { motion } from "motion/react";
import { Clock } from "lucide-react";
import { cn } from "@/lib/utils";
import type { ComponentProps } from "react";

export type CountdownProps = Omit<
  ComponentProps<"div">,
  | "onDrag"
  | "onDragStart"
  | "onDragEnd"
  | "onAnimationStart"
  | "onAnimationEnd"
  | "onAnimationIteration"
> &
  UseCountdownOptions;

export function Countdown({
  loading = false,
  onTick,
  resetOnLoadingChange = true,
  className,
  ...props
}: CountdownProps) {
  const { formattedSeconds, formattedMilliseconds, elapsedTime } = useCountdown(
    {
      loading,
      onTick,
      resetOnLoadingChange,
    }
  );

  return (
    <motion.div
      layoutId="countdown"
      key={elapsedTime === 0 ? "countdown-0" : "countdown"}
      className={cn(
        "flex items-center gap-2 text-xs font-medium bg-base-850/90 px-2.5 py-1.5 rounded-full",
        "shadow-elevation-dark-two",
        "h-7 min-w-24",
        "border border-base-700 text-base-50",
        loading ? "text-cyan" : "text-base-150",
        className
      )}
      {...props}
    >
      <Clock
        className={cn(
          "w-3.5 h-3.5 text-current",
          loading && "animate-[spin_3s_linear_infinite]"
        )}
      />
      <div>
        <div
          style={{ fontVariantNumeric: "tabular-nums" } as React.CSSProperties}
          className="flex items-baseline font-medium tracking-tight"
        >
          <div className="flex items-baseline gap-[2px]">
            <span
              className={cn(
                "text-sm transition-colors duration-200",
                loading ? "text-cyan" : "text-base-100"
              )}
            >
              {formattedSeconds}
            </span>
            <span
              className={cn(
                "text-[10px] font-medium transition-colors duration-200",
                loading ? "text-cyan-light" : "text-base-200"
              )}
            >
              s
            </span>
          </div>
          <span
            className={cn(
              "mx-0.5 transition-colors duration-200",
              loading ? "text-cyan-light/70" : "text-base-300"
            )}
          >
            .
          </span>
          <div className="flex items-baseline">
            <span
              className={cn(
                "text-sm transition-colors duration-200",
                loading ? "text-cyan" : "text-base-200"
              )}
            >
              {formattedMilliseconds}
            </span>
            <span
              className={cn(
                "text-[10px] font-medium transition-colors duration-200 ml-0.5",
                loading ? "text-cyan-light" : "text-base-200"
              )}
            >
              ms
            </span>
          </div>
        </div>
      </div>
    </motion.div>
  );
}

export interface UseCountdownOptions {
  loading?: boolean;
  onTick?: (seconds: number, milliseconds: number) => void;
  resetOnLoadingChange?: boolean;
}

export interface UseCountdownReturn {
  elapsedTime: number;
  milliseconds: number;
  formattedSeconds: string;
  formattedMilliseconds: string;
  isRunning: boolean;
  reset: () => void;
  start: () => void;
  stop: () => void;
}

export function useCountdown({
  loading = false,
  onTick,
  resetOnLoadingChange = true,
}: UseCountdownOptions = {}): UseCountdownReturn {
  const [elapsedTime, setElapsedTime] = useState(0);
  const [milliseconds, setMilliseconds] = useState(0);
  const [isRunning, setIsRunning] = useState(false);

  const reset = useCallback(() => {
    setElapsedTime(0);
    setMilliseconds(0);
  }, []);

  const start = useCallback(() => {
    setIsRunning(true);
  }, []);

  const stop = useCallback(() => {
    setIsRunning(false);
  }, []);

  // Handle loading prop changes
  useEffect(() => {
    if (loading) {
      if (resetOnLoadingChange) {
        reset();
      }
      start();
    } else {
      stop();
    }
  }, [loading, resetOnLoadingChange, reset, start, stop]);

  // Timer effect
  useEffect(() => {
    let timer: NodeJS.Timeout;
    let msTimer: NodeJS.Timeout;

    if (isRunning) {
      timer = setInterval(() => {
        setElapsedTime((prev) => prev + 1);
      }, 1000);

      msTimer = setInterval(() => {
        setMilliseconds((prev) => (prev + 10) % 1000);
      }, 10);
    }

    return () => {
      if (timer) clearInterval(timer);
      if (msTimer) clearInterval(msTimer);
    };
  }, [isRunning]);

  // Tick callback effect
  useEffect(() => {
    if (onTick) {
      onTick(elapsedTime, milliseconds);
    }
  }, [elapsedTime, milliseconds, onTick]);

  const formattedSeconds = elapsedTime.toString().padStart(2, "0");
  const formattedMilliseconds = Math.floor(milliseconds / 10)
    .toString()
    .padStart(2, "0");

  return {
    elapsedTime,
    milliseconds,
    formattedSeconds,
    formattedMilliseconds,
    isRunning,
    reset,
    start,
    stop,
  };
}
