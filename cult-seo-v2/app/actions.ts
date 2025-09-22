"use server";

import { z } from "zod/v3";

import { Redis } from "@upstash/redis";
import { redirect } from "next/navigation";

import { convertToHttps } from "@/lib/utils";
import { evaluateAll } from "@/lib/seo";
import { setupCrawling } from "@/lib/crawl";
import { fetchCrUXData } from "@/lib/web-vitals";

import {
  SEOData,
  WebVitals,
  CollectionPeriod,
  CoreVitalsAssessment,
} from "../lib/types";

// Initialize Upstash Redis client only if environment variables are available
let redis: Redis | null = null;
if (
  process.env.KV_REST_API_URL_CLEAN_MY_SEO &&
  process.env.KV_REST_API_TOKEN_CLEAN_MY_SEO
) {
  try {
    redis = new Redis({
      url: process.env.KV_REST_API_URL_CLEAN_MY_SEO,
      token: process.env.KV_REST_API_TOKEN_CLEAN_MY_SEO,
    });
  } catch (error) {
    console.warn("Failed to initialize Redis client:", error);
    redis = null;
  }
}

// Define schema for form data validation
const formDataSchema = z.object({
  url: z.string().url({ message: "Invalid URL" }),
});

/**
 * Crawls SEO data for the given URL.
 * @param _ Unused parameter.
 * @param formData Form data containing the URL.
 */
async function crawlSeoDataSubAction(_: any, formData: FormData) {
  const url = formData.get("url") as string; // Extract URL from FormData
  const convertedUrl = convertToHttps(url); // Convert URL to HTTPS

  console.log({ url });
  console.log({ convertedUrl });

  try {
    // Call setupCrawling and wait for it to finish and return the data
    const results = await setupCrawling(convertedUrl);
    return results;
  } catch (error) {
    console.error(`Error during the SEO data crawl for ${url}:`, error);
    throw error;
  }
}

/**
 * Fetches performance data for the given URL.
 * @param _ Unused parameter.
 * @param formData Form data containing the URL.
 */
async function perfDataSubAction(_: any, formData: FormData) {
  const url = formData.get("url") as string;
  const convertedUrl = convertToHttps(url); // Convert URL to HTTPS

  try {
    const perfData = await fetchCrUXData(convertedUrl);
    return perfData;
  } catch (error) {
    console.error(`Failed to fetch performance data for URL ${url}:`, error);
    return null;
  }
}

interface ScrapeFormState {
  allSeoData: SEOData[];
  rawWebVitals: {
    record: {
      key: {
        url: string;
      };
      metrics: WebVitals;
      collectionPeriod: CollectionPeriod;
    };
  } | null;
  coreVitalsAssessment: CoreVitalsAssessment | null;
}

/**
 * Rate limiter to prevent excessive requests.
 * @param key Redis key to track requests.
 * @param limit Maximum allowed requests in the time window.
 * @param window Time window in seconds.
 * @returns Whether the request is allowed.
 */
async function rateLimiter(
  key: string,
  limit: number,
  window: number
): Promise<boolean> {
  // If Redis is not available, allow all requests (no rate limiting)
  if (!redis) {
    console.warn("Redis not available, skipping rate limiting");
    return true;
  }

  try {
    const now = Math.floor(Date.now() / 1000);
    const keyWithWindow = `${key}:${Math.floor(now / window)}`;

    const currentCount = await redis.incr(keyWithWindow);
    if (currentCount === 1) {
      await redis.expire(keyWithWindow, window);
    }

    return currentCount <= limit;
  } catch (error) {
    console.warn("Rate limiting failed, allowing request:", error);
    return true;
  }
}

/**
 * Recursively removes `rawData` fields from the SEO feedback object.
 * @param seoFeedback SEO feedback object.
 * @returns Cleaned SEO feedback object without `rawData` fields.
 */
function omitRawDataFromSEOFeedback(seoFeedback: any): any {
  if (seoFeedback) {
    for (const key in seoFeedback) {
      if (seoFeedback[key] && typeof seoFeedback[key] === "object") {
        if (seoFeedback[key].hasOwnProperty("rawData")) {
          delete seoFeedback[key].rawData;
        }
        omitRawDataFromSEOFeedback(seoFeedback[key]);
      }
    }
  }
  return seoFeedback;
}

/**
 * Handles combined actions for the given URL, including crawling SEO data and fetching performance data.
 * Also applies rate limiting and stores the results in Redis.
 * @param prevState Previous state (unused).
 * @param formData Form data containing the URL.
 * @returns The combined scrape form state along with SEO feedback and OpenGraph data.
 */
export async function combinedUrlActions(
  prevState: any,
  formData: FormData
): Promise<
  | (ScrapeFormState & {
      seoFeedback: any;
      ogImageData: any;
      timestamp: string;
    })
  | null
> {
  const url = formData.get("url") as string;
  const result = formDataSchema.safeParse({ url });

  if (!result.success) {
    // Redirect if the URL is invalid
    redirect("/?status=invalid_url");
  }

  // Apply rate limiting to prevent excessive requests
  const rateLimitKey = `rate_limit:${url}`;
  const limit = 10; // Limit to 10 requests
  const window = 60; // Per 60 seconds

  const allowed = await rateLimiter(rateLimitKey, limit, window);
  if (!allowed) {
    console.log(`Rate limit exceeded for URL: ${url}`);
    redirect("/?status=rate_limit_exceeded");
  }

  try {
    // Run SEO data crawling and performance data fetching in parallel
    const [allSeoData, perfData] = await Promise.all([
      crawlSeoDataSubAction(prevState, formData),
      perfDataSubAction(prevState, formData),
    ]);

    const scrapeFormState: ScrapeFormState = {
      allSeoData: allSeoData ?? [],
      rawWebVitals: perfData?.rawWebVitals ?? null,
      coreVitalsAssessment: perfData?.coreVitalsAssessment ?? null,
    };

    // Evaluate SEO feedback and extract OpenGraph data
    let seoFeedback =
      scrapeFormState.allSeoData.length > 0
        ? evaluateAll(scrapeFormState.allSeoData, scrapeFormState.rawWebVitals)
        : null;
    const ogImageData =
      scrapeFormState.allSeoData.length > 0
        ? scrapeFormState.allSeoData[0].openGraph
        : null;

    // Remove `rawData` field from SEO feedback
    seoFeedback = omitRawDataFromSEOFeedback(seoFeedback);

    // Generate a timestamp for the current operation
    const timestamp = new Date().toISOString();

    return {
      ...scrapeFormState,
      seoFeedback,
      ogImageData,
      timestamp,
    };
  } catch (error) {
    console.error(`Failed to process combined actions for URL ${url}:`, error);
    return null;
  }
}

/**
 * Analyzes the SEO data and generates improvements based on the current SEO feedback.
 * @param result The result from combinedUrlActions which includes SEO data, OpenGraph data, etc.
 * @returns The original and updated SEOData with improvements.
 */

export interface SEODiff {
  originalData: {
    title: string;
    metaDescription: string;
    keywords: string;
    headings: Record<string, string[]>;
    content: string;
    images: Array<{ src: string; alt: string }>;
    links: Array<{ text: string; href: string }>;
    openGraph: {
      title: string;
      description: string;
    };
  };
  improvedData: {
    title?: string;
    metaDescription?: string;
    keywords?: string;
    headings?: Record<string, string[]>;
    contentOptimization?: {
      suggestedLength: string;
      readabilityScore: number;
      paragraphStructure: string[];
      callToAction: string;
    };
    imageOptimization?: {
      improvedAltTexts: Array<{
        src: string;
        currentAlt: string;
        improvedAlt: string;
      }>;
      optimizationTips: string[];
    };
    technicalSEO?: {
      urlStructure: string;
      internalLinking: string[];
      schemaMarkup: string[];
    };
    socialMedia?: {
      enhancedOpenGraph: {
        title: string;
        description: string;
      };
      twitterCard: {
        title: string;
        description: string;
      };
    };
    contentSuggestions?: {
      faqSuggestions: string[];
      relatedTopics: string[];
      contentGaps: string[];
    };
  };
  children?: any;
}
