"use client";

import { motion } from "motion/react";
import React, { useState } from "react";
import { Copy, Check } from "lucide-react";
import { CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { getIcon } from "./icons";
import { toast } from "sonner";
import { cn } from "@/lib/utils";

interface SEOComparisonCardProps {
  icon: string;
  title: string;
  currentValue: string;
  improvedValue: string;
  currentLabel?: string;
  improvedLabel?: string;
  index?: number;
  className?: string;
  onClick?: () => void;
  showCopyButton?: boolean;
}

export function SEOComparisonCard({
  icon,
  title,
  currentValue,
  improvedValue,
  currentLabel = "Current",
  improvedLabel = "Improved",
  index = 0,
  className = "",
  onClick,
  showCopyButton = true,
}: SEOComparisonCardProps) {
  const [copied, setCopied] = useState(false);

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      toast.success("Text copied to clipboard");
      setTimeout(() => setCopied(false), 2000);
    } catch (err) {
      toast.error("Could not copy text");
    }
  };

  const handleClick = () => {
    if (onClick) {
      onClick();
    } else {
      copyToClipboard(improvedValue);
    }
  };

  return (
    <motion.div
      className={cn(
        `rounded-[9px] cursor-pointer px-px pb-px shadow-inner-shadow bg-base-900 w-full `,
        className
      )}
      initial={{ opacity: 0, y: 10 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.5, delay: index * 0.1 }}
      onClick={handleClick}
    >
      <CardHeader className="flex items-center pl-2 pt-3 pb-0 flex-row">
        <span className="mt-1">{getIcon(icon)}</span>
        <CardTitle className="ml-2 text-sm pb-4">{title}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-3 justify-center pb-2 pl-3 pr-1">
        <div className="text-base-200 flex flex-col pr-2 gap-1">
          <span className="text-base-300/80 text-[10px] w-8 px-0.5 py-0.5">
            {currentLabel}
          </span>
          <div className="text-[10px] pr-3 gap-1 max-w-fit bg-base-800 rounded-lg py-1.5 px-2 border border-dashed border-base-100/20">
            {currentValue || "No content"}
          </div>
        </div>
        <div className="text-base-200 flex flex-col pr-2 gap-0 mt-1 relative group">
          <span className="text-green-light text-[10px] bg-black/40 max-w-[7rem] px-0.5 py-0.5 rounded-t-sm text-center">
            {improvedLabel}
          </span>
          <div className="text-[10px] pr-3 gap-1 bg-black/40 rounded-b-lg rounded-br-lg py-2.5 px-2">
            {improvedValue}
          </div>
          {showCopyButton && (
            <motion.div
              className="absolute top-0.5 bg-black/40 rounded-t-md rounded-l-md p-1 right-2 hidden group-hover:block transition-all duration-300 ease-in-out"
              initial={{ scale: 0, opacity: 0 }}
              animate={{ scale: copied ? 1.2 : 1, opacity: 1 }}
              transition={{ duration: 0.2 }}
            >
              {copied ? (
                <Check className="text-green-light size-3" />
              ) : (
                <Copy className="text-base-200 size-3" />
              )}
            </motion.div>
          )}
        </div>
      </CardContent>
    </motion.div>
  );
}
