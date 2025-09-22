"use client";

import { motion, useMotionValue, useScroll, useTransform } from "motion/react";
import Link from "next/link";
import { useEffect } from "react";
import { Logo } from "./ui/logo";

function useBoundedScroll(threshold) {
  let { scrollY } = useScroll();
  let scrollYBounded = useMotionValue(0);
  let scrollYBoundedProgress = useTransform(
    scrollYBounded,
    [0, threshold],
    [0, 1]
  );

  useEffect(() => {
    return scrollY.on("change", (current) => {
      let previous = scrollY.getPrevious();
      let diff = current - previous;
      let newScrollYBounded = scrollYBounded.get() + diff;

      scrollYBounded.set(clamp(newScrollYBounded, 0, threshold));
    });
  }, [threshold, scrollY, scrollYBounded]);

  return { scrollYBounded, scrollYBoundedProgress };
}

export default function Header({ children }) {
  let { scrollYBoundedProgress } = useBoundedScroll(200);
  let scrollYBoundedProgressDelayed = useTransform(
    scrollYBoundedProgress,
    [0, 0.75, 1],
    [0, 0, 1]
  );

  return (
    <div className="relative flex-1 h-full">
      <div className="fixed top-0 left-0 right-0 flex justify-center z-10">
        <motion.header
          style={{
            height: useTransform(
              scrollYBoundedProgressDelayed,
              [0, 1],
              [80, 50]
            ),
          }}
          className="w-full max-w-[61rem] flex h-20 shadow backdrop-blur-md bg-[rgba(45,45,45,0.28)] rounded-xl"
        >
          <div className="mx-auto flex w-full items-center justify-between px-8 ">
            <Link href="/">
              <motion.p
                style={{
                  scale: useTransform(
                    scrollYBoundedProgressDelayed,
                    [0, 1],
                    [1, 0.9]
                  ),
                }}
                className="flex origin-left items-center text-xl font-semibold uppercase gap-2"
              >
                <Logo />
                <span className="-ml-1 text-2xl tracking-[-.075em] text-base-200">
                  Clean
                </span>
                <span className="-ml-1 inline-block -rotate-90 text-[10px] leading-[0] text-base-200">
                  My
                </span>
                <span className="-ml-1 text-2xl tracking-[-.075em] text-base-200">
                  SEO
                </span>
              </motion.p>
            </Link>
            <motion.nav
              style={{
                opacity: useTransform(
                  scrollYBoundedProgressDelayed,
                  [0, 1],
                  [1, 0]
                ),
              }}
              className="flex space-x-4 text-sm font-medium text-base-300"
            >
              <a
                target="_blank"
                rel="noopener noreferrer"
                href="https://newcult.co"
              >
                Download
              </a>
            </motion.nav>
          </div>
        </motion.header>
      </div>
      <div>{children}</div>
    </div>
  );
}

function clamp(number, min, max) {
  return Math.min(Math.max(number, min), max);
}
