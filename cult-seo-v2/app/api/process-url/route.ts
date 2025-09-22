import { setupCrawling } from "@/lib/crawl";
import { evaluateAll } from "@/lib/seo";
import {
  CollectionPeriod,
  CoreVitalsAssessment,
  SEOData,
  WebVitals,
} from "@/lib/types";
import { convertToHttps } from "@/lib/utils";
import { fetchCrUXData } from "@/lib/web-vitals";

import { NextRequest, NextResponse } from "next/server";
import { z } from "zod/v3";

// Helper function to create error responses
const errorResponse = (message: string, status: number): NextResponse =>
  NextResponse.json({ success: false, message }, { status });

// Function to handle POST requests
export async function POST(req: NextRequest) {
  try {
    // Parse request data
    const { url } = await req.json();
    if (!url) return errorResponse("URL is required", 400);

    // Validate URL
    const parsed = formDataSchema.safeParse({ url });
    if (!parsed.success) {
      return errorResponse("Invalid URL", 400);
    }

    const result = await combinedUrlActions(url);
    if (!result) {
      return errorResponse("Failed to process URL", 500);
    }

    return NextResponse.json(result);
  } catch (error) {
    return errorResponse(error.message, 500);
  }
}

// Define schema for form data validation
const formDataSchema = z.object({
  url: z.string().url({ message: "Invalid URL" }),
});

async function crawlSiteSeo(url: string) {
  const convertedUrl = convertToHttps(url);
  console.log({ url });
  console.log({ convertedUrl });
  const results = await setupCrawling(convertedUrl);
  return results;
}

async function getWebVitals(url: string) {
  const convertedUrl = convertToHttps(url);
  const perfData = await fetchCrUXData(convertedUrl);
  return perfData;
}

async function combinedUrlActions(url: string): Promise<
  | (ScrapeFormState & {
      seoFeedback: any;
      ogImageData: any;
      timestamp: string;
    })
  | null
> {
  try {
    // Run SEO data crawling and performance data fetching in parallel
    const [allSeoData, perfData] = await Promise.all([
      crawlSiteSeo(url),
      getWebVitals(url),
    ]);

    const scrapeFormState: ScrapeFormState = {
      allSeoData: allSeoData ?? [],
      rawWebVitals: perfData ?? null,
      coreVitalsAssessment: null, // Update this as needed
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

    seoFeedback = omitRawDataFromSEOFeedback(seoFeedback);

    // Generate a timestamp for the current operation
    const timestamp = new Date().toISOString();

    // await storeScrapeResults(scrapeFormState);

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
