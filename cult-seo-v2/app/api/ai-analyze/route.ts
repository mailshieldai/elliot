import { NextRequest, NextResponse } from "next/server";

import { openai } from "@ai-sdk/openai";
import { generateObject } from "ai";
import { z } from "zod";
import { removeEmptyHeadings } from "@/lib/utils";
import { Ratelimit } from "@upstash/ratelimit";
import { Redis } from "@upstash/redis";
import {
  createBasicSEOPrompt,
  createContentOptimizationPrompt,
  createImageOptimizationPrompt,
  createTechnicalSEOPrompt,
  createSocialMediaPrompt,
  createContentStrategyPrompt,
} from "./prompt";

export const maxDuration = 60;

// Define schema for expected input and output data
const SEODiffSchema = z.object({
  originalData: z.object({
    title: z.string(),
    metaDescription: z.string(),
    keywords: z.string(),
    headings: z.record(z.string(), z.array(z.string())),
    content: z.string(),
    images: z.array(
      z.object({
        src: z.string(),
        alt: z.string(),
      })
    ),
    links: z.array(
      z.object({
        text: z.string(),
        href: z.string(),
      })
    ),
    openGraph: z.object({
      title: z.string(),
      description: z.string(),
    }),
  }),
  improvedData: z.object({
    title: z.string().optional(),
    metaDescription: z.string().optional(),
    keywords: z.string().optional(),
    headings: z.record(z.string(), z.array(z.string())).optional(),
    contentOptimization: z
      .object({
        suggestedLength: z.string(),
        readabilityScore: z.number(),
        paragraphStructure: z.array(z.string()),
        callToAction: z.string(),
      })
      .optional(),
    imageOptimization: z
      .object({
        improvedAltTexts: z.array(
          z.object({
            src: z.string(),
            currentAlt: z.string(),
            improvedAlt: z.string(),
          })
        ),
        optimizationTips: z.array(z.string()),
      })
      .optional(),
    technicalSEO: z
      .object({
        urlStructure: z.string(),
        internalLinking: z.array(z.string()),
        schemaMarkup: z.array(z.string()),
      })
      .optional(),
    socialMedia: z
      .object({
        enhancedOpenGraph: z.object({
          title: z.string(),
          description: z.string(),
        }),
        twitterCard: z.object({
          title: z.string(),
          description: z.string(),
        }),
      })
      .optional(),
    contentSuggestions: z
      .object({
        faqSuggestions: z.array(z.string()),
        relatedTopics: z.array(z.string()),
        contentGaps: z.array(z.string()),
      })
      .optional(),
  }),
});

// Helper function to create error responses
const errorResponse = (message: string, status: number): NextResponse =>
  NextResponse.json({ success: false, message }, { status });

// Initialize rate limiting if environment variables are set
let ratelimit: Ratelimit | null = null;
if (process.env.KV_REST_API_URL && process.env.KV_REST_API_TOKEN) {
  ratelimit = new Ratelimit({
    redis: new Redis({
      url: process.env.KV_REST_API_URL,
      token: process.env.KV_REST_API_TOKEN,
    }),
    limiter: Ratelimit.fixedWindow(29, "1 d"),
    ephemeralCache: new Map(),
    analytics: true,
  });
}

// Function to generate improved data using the AI model
const generateImprovedData = async (
  schema: any,
  prompt: string
): Promise<any> => {
  return generateObject({
    model: openai("gpt-4.1"),
    schema,
    // providerOptions: {
    //   openai: {
    //     reasoningEffort: "low",
    //     temperature: 0.3, // Lower temperature for more consistent responses
    //   },
    // },
    prompt,
  });
};

// Function to handle POST requests
export async function POST(req: NextRequest) {
  // Check rate limit
  if (ratelimit) {
    const ip = req.headers.get("x-real-ip") ?? "local";
    const rl = await ratelimit.limit(`ai-analyze:${ip}`);
    if (!rl.success) {
      console.error("Rate limit exceeded for AI analyze:", ip);
      return errorResponse(
        "You've reached your maximum AI usage for today. You can use the manual editor and get 5 more free AI requests tomorrow",
        429
      );
    }
  }

  try {
    // Parse request data
    const requestData = await req.json();
    console.log("Request data received:", JSON.stringify(requestData, null, 2));

    const { seoFeedback, allSeoData } = requestData;

    // Validate that allSeoData exists and has at least one item
    if (!allSeoData || !Array.isArray(allSeoData) || allSeoData.length === 0) {
      console.error("Invalid allSeoData:", allSeoData);
      return NextResponse.json(
        {
          error:
            "Invalid SEO data structure. allSeoData must be a non-empty array.",
        },
        { status: 400 }
      );
    }

    const seoData = allSeoData[0];
    if (!seoData) {
      console.error("No SEO data found in allSeoData[0]");
      return NextResponse.json(
        { error: "No SEO data found in the first item of allSeoData." },
        { status: 400 }
      );
    }

    const {
      title,
      metaDescription,
      keywords,
      headings,
      content,
      images,
      links,
      openGraph,
    } = seoData;

    // Validate required fields
    if (!title || !metaDescription || !headings) {
      console.error("Missing required fields:", {
        title,
        metaDescription,
        headings,
      });
      return NextResponse.json(
        { error: "Required fields are missing in the SEO data." },
        { status: 400 }
      );
    }

    // Validate headings structure
    if (typeof headings !== "object" || headings === null) {
      console.error("Invalid headings structure:", headings);
      return NextResponse.json(
        { error: "Headings must be an object." },
        { status: 400 }
      );
    }

    // Filter headings to remove empty entries
    const filteredHeadings = removeEmptyHeadings(headings);

    // Prepare original data for AI processing
    const originalData = {
      title: title.trim(),
      metaDescription: metaDescription.trim(),
      keywords: (keywords || "").trim(),
      headings: filteredHeadings,
      content: (content || "").trim(),
      images: images || [],
      links: links || [],
      openGraph: {
        title: (openGraph?.title || title).trim(),
        description: (openGraph?.description || metaDescription).trim(),
      },
    };

    // Define schemas for each specialized analysis
    const basicSEOSchema = z.object({
      title: z
        .string()
        .describe("The improved title of the webpage.")
        .optional(),
      metaDescription: z
        .string()
        .describe("The improved meta description of the webpage.")
        .optional(),
      keywords: z
        .string()
        .describe("The improved keywords for the webpage.")
        .optional(),
      headings: z
        .record(z.string(), z.array(z.string()))
        .describe("The improved headings of the webpage.")
        .optional(),
    });

    const contentOptimizationSchema = z.object({
      suggestedLength: z
        .string()
        .describe("Recommended content length with reasoning."),
      readabilityScore: z.number().describe("Readability score from 1-10."),
      paragraphStructure: z
        .array(z.string())
        .describe("Suggested paragraph structure improvements."),
      callToAction: z
        .string()
        .describe("Suggested call-to-action for the page."),
    });

    const imageOptimizationSchema = z.object({
      improvedAltTexts: z
        .array(
          z.object({
            src: z.string(),
            currentAlt: z.string(),
            improvedAlt: z.string(),
          })
        )
        .describe("Improved alt texts for images."),
      optimizationTips: z
        .array(z.string())
        .describe("General image optimization tips."),
    });

    const technicalSEOSchema = z.object({
      urlStructure: z.string().describe("URL structure recommendations."),
      internalLinking: z
        .array(z.string())
        .describe("Internal linking suggestions."),
      schemaMarkup: z
        .array(z.string())
        .describe("Schema markup recommendations."),
    });

    const socialMediaSchema = z.object({
      enhancedOpenGraph: z.object({
        title: z.string().describe("Enhanced Open Graph title."),
        description: z.string().describe("Enhanced Open Graph description."),
      }),
      twitterCard: z.object({
        title: z.string().describe("Enhanced Twitter card title."),
        description: z.string().describe("Enhanced Twitter card description."),
      }),
    });

    const contentStrategySchema = z.object({
      faqSuggestions: z
        .array(z.string())
        .describe("Suggested FAQ questions to add."),
      relatedTopics: z.array(z.string()).describe("Related topics to cover."),
      contentGaps: z.array(z.string()).describe("Content gaps to fill."),
    });

    // Run AI analyses in parallel with fluid compute enabled
    console.log("Running parallel SEO analyses with fluid compute...");

    const [
      basicSEO,
      contentOptimization,
      imageOptimization,
      technicalSEO,
      socialMedia,
      contentStrategy,
    ] = await Promise.allSettled([
      generateImprovedData(basicSEOSchema, createBasicSEOPrompt(originalData)),
      generateImprovedData(
        contentOptimizationSchema,
        createContentOptimizationPrompt(originalData)
      ),
      generateImprovedData(
        imageOptimizationSchema,
        createImageOptimizationPrompt(originalData)
      ),
      generateImprovedData(
        technicalSEOSchema,
        createTechnicalSEOPrompt(originalData)
      ),
      generateImprovedData(
        socialMediaSchema,
        createSocialMediaPrompt(originalData)
      ),
      generateImprovedData(
        contentStrategySchema,
        createContentStrategyPrompt(originalData)
      ),
    ]);

    // Helper function to extract results or provide defaults
    const extractResult = (
      result: PromiseSettledResult<any>,
      defaultValue: any = {}
    ) => {
      if (result.status === "fulfilled") {
        return result.value.object || result.value;
      } else {
        console.warn("AI analysis failed:", result.reason);
        return defaultValue;
      }
    };

    // Combine results with fallback handling
    const improvedData = {
      ...extractResult(basicSEO),
      contentOptimization: extractResult(contentOptimization, {
        suggestedLength: "Content length analysis unavailable",
        readabilityScore: 5,
        paragraphStructure: ["Structure analysis unavailable"],
        callToAction: "CTA analysis unavailable",
      }),
      imageOptimization: extractResult(imageOptimization, {
        improvedAltTexts: [],
        optimizationTips: ["Image optimization analysis unavailable"],
      }),
      technicalSEO: extractResult(technicalSEO, {
        urlStructure: "Technical SEO analysis unavailable",
        internalLinking: [],
        schemaMarkup: [],
      }),
      socialMedia: extractResult(socialMedia, {
        enhancedOpenGraph: {
          title: originalData.title,
          description: originalData.metaDescription,
        },
        twitterCard: {
          title: originalData.title,
          description: originalData.metaDescription,
        },
      }),
      contentSuggestions: extractResult(contentStrategy, {
        faqSuggestions: [],
        relatedTopics: [],
        contentGaps: [],
      }),
    };

    console.log(
      "Parallel AI analysis completed:",
      JSON.stringify(improvedData, null, 2)
    );

    const response = { originalData, improvedData };

    // Validate the response data
    const validationResult = SEODiffSchema.safeParse(response);
    if (!validationResult.success) {
      console.error("Validation failed:", validationResult.error);
      return NextResponse.json(
        { error: "Validation failed.", details: validationResult.error },
        { status: 500 }
      );
    }

    console.log("Response validated successfully");
    return NextResponse.json(response);
  } catch (error) {
    console.error("Error in AI analyze route:", error);
    const errorMessage =
      error instanceof Error ? error.message : "Unknown error occurred";
    return errorResponse(errorMessage, 500);
  }
}
