import {
  SEOData,
  SEODetail,
  SEODetails,
  SEOFeedback,
  TechnicalSEOData,
  SEOWeights,
} from "@/lib/types";
import { calculateSemanticRelevance, levenshteinDistance } from "./utils";

const SCORE_THRESHOLDS = {
  title: { min: 50, max: 60, optimalScore: 10, suboptimalScore: 5 },
  metaDescription: { min: 120, max: 160, optimalScore: 10, suboptimalScore: 5 },
  keywords: {
    optimalDensity: 1,
    excessiveDensity: 2.5,
    optimalScore: 10,
    suboptimalScore: 5,
  },
  images: { optimalScore: 5, suboptimalScore: 2 },
  headings: { optimalScore: 5, suboptimalScore: 2 },
  technical: { optimalScore: 10, suboptimalScore: 5 },
};

// SEO scoring weights - these determine the relative importance of each metric
const SEO_WEIGHTS: SEOWeights = {
  title: 0.25, // Most important for SEO
  metaDescription: 0.2, // Very important for click-through rates
  keywords: 0.15, // Important for relevance
  headings: 0.15, // Important for structure
  technical: 0.15, // Important for user experience
  images: 0.1, // Less critical but still important
};

const calculateDeviationScore = (
  value: number,
  thresholds: {
    min: number;
    max: number;
    optimalScore: number;
    suboptimalScore: number;
  }
): { score: number; feedback: string } => {
  const deviation = Math.max(thresholds.min - value, value - thresholds.max, 0);
  return deviation > 0
    ? {
        score: thresholds.suboptimalScore,
        feedback: `Value is ${deviation} characters off optimal range.`,
      }
    : {
        score: thresholds.optimalScore,
        feedback: "Value is within the optimal range.",
      };
};

export const FEEDBACK_MESSAGES = {
  title: {
    positive: {
      optimalLength: "Title is within the optimal length. (50-60 characters)",
      optimalSemantic: "Title is well-optimized and relates to page content.",
    },
    negative: {
      length: "Title length should be between 50-60 characters for better SEO.",
      relevance:
        "Title does not reflect content topics well. Consider using relevant keywords and phrases from the content.",
      truncation:
        "Title may be truncated in search results. Aim for a concise and descriptive title.",
      missing:
        "No title found. Adding an SEO-friendly title can significantly improve your score.",
    },
  },
  metaDescription: {
    positive: {
      optimal: "Meta description is at an optimal length.",
    },
    negative: {
      length: "Meta description length should be between 120-160 characters.",
      keywords:
        "Meta description does not include primary keywords. Incorporate relevant keywords to improve visibility.",
      truncation:
        "Meta description may be truncated in search results. Keep it concise while still being descriptive.",
      missing:
        "No meta description found. Consider adding one that is SEO-friendly.",
    },
  },
  images: {
    positive: {
      correct: "All images have appropriate alt text, enhancing SEO.",
    },
    negative: {
      someImages:
        "Some images lack alt text. Ensure all images have alt text to improve SEO.",
      noImages:
        "No images present in the content. Consider adding relevant images to enhance user experience and SEO.",
      altText:
        "Descriptive alt text helps search engines understand image content and improves accessibility.",
    },
  },
  keywords: {
    positive: {
      optimal:
        "Keyword density is within the optimal range, enhancing SEO without risking penalty for stuffing.",
    },
    negative: {
      density:
        "Keyword density is too high, which may risk penalties for stuffing.",
      stuffing:
        "Excessive keyword density may be perceived as keyword stuffing. Focus on using keywords naturally and strategically.",
      underused:
        "Keywords are underused. Consider using them more frequently to improve SEO.",
      incorporation:
        "Low keyword density may affect SEO. Try to incorporate primary keywords more naturally throughout the content.",
      missing:
        "No keywords provided. Include relevant keywords to perform keyword analysis.",
    },
  },
  headings: {
    positive: {
      optimal: "Headings are well-structured and appropriately hierarchical.",
    },
    negative: {
      structure:
        "Headings should follow a logical hierarchy (H1 > H2 > H3). Improve heading structure for better SEO and readability.",
      keywords:
        "Headings do not include primary keywords. Incorporate relevant keywords in headings to improve SEO.",
      missing:
        "Headings are poorly structured. Using a proper heading structure can enhance SEO.",
    },
  },
};

// Technical SEO evaluation functions
const checkSSL = (url: string): boolean => {
  return url.startsWith("https://");
};

const analyzeURLStructure = (url: string): number => {
  try {
    const urlObj = new URL(url);
    const pathname = urlObj.pathname;

    // Check URL length (shorter is better)
    const lengthScore = Math.max(0, 100 - url.length * 2);

    // Check for keywords in URL
    const hasKeywords = /[a-z-]+/.test(pathname) && pathname.length > 1;
    const keywordScore = hasKeywords ? 20 : 0;

    // Check for clean structure (no excessive slashes or parameters)
    const cleanStructure = !pathname.includes("//") && !pathname.includes("?");
    const structureScore = cleanStructure ? 20 : 0;

    return Math.min(100, lengthScore + keywordScore + structureScore);
  } catch {
    return 0;
  }
};

const checkMobileOptimization = (seoData: SEOData): boolean => {
  // Check for viewport meta tag
  const hasViewport = seoData.rawData?.includes("viewport") || false;

  // Check for responsive design indicators
  const hasResponsiveCSS = seoData.rawData?.includes("@media") || false;

  return hasViewport || hasResponsiveCSS;
};

const detectSchemaMarkup = (seoData: SEOData): boolean => {
  // Check for JSON-LD schema markup
  const hasJsonLd = seoData.rawData?.includes("application/ld+json") || false;

  // Check for microdata
  const hasMicrodata = seoData.rawData?.includes("itemscope") || false;

  return hasJsonLd || hasMicrodata;
};

const calculatePageSpeedScore = (webVitals: any): number => {
  if (!webVitals?.record?.metrics) return 50; // Default score if no data

  const metrics = webVitals.record.metrics;

  // Calculate score based on Core Web Vitals
  let score = 100;

  // LCP (Largest Contentful Paint) - should be under 2.5s
  if (metrics.largest_contentful_paint?.percentiles?.p75) {
    const lcp = parseFloat(
      metrics.largest_contentful_paint.percentiles.p75.toString()
    );
    if (lcp > 4000) score -= 30;
    else if (lcp > 2500) score -= 20;
    else if (lcp > 2000) score -= 10;
  }

  // FID (First Input Delay) - should be under 100ms
  if (metrics.first_input_delay?.percentiles?.p75) {
    const fid = parseFloat(
      metrics.first_input_delay.percentiles.p75.toString()
    );
    if (fid > 300) score -= 25;
    else if (fid > 100) score -= 15;
    else if (fid > 50) score -= 5;
  }

  // CLS (Cumulative Layout Shift) - should be under 0.1
  if (metrics.cumulative_layout_shift?.percentiles?.p75) {
    const cls = parseFloat(
      metrics.cumulative_layout_shift.percentiles.p75.toString()
    );
    if (cls > 0.25) score -= 25;
    else if (cls > 0.1) score -= 15;
    else if (cls > 0.05) score -= 5;
  }

  return Math.max(0, score);
};

// Evaluate the SEO score and feedback for technical SEO
const evaluateTechnicalSEO = (seoData: SEOData, webVitals?: any): SEODetail => {
  const sslScore = checkSSL(seoData.url) ? 100 : 0;
  const urlStructureScore = analyzeURLStructure(seoData.url);
  const mobileOptimized = checkMobileOptimization(seoData);
  const hasSchemaMarkup = detectSchemaMarkup(seoData);
  const pageSpeedScore = calculatePageSpeedScore(webVitals);

  // Calculate internal and external links
  const internalLinks =
    seoData.links?.filter(
      (link) =>
        link.href.startsWith("/") ||
        link.href.includes(new URL(seoData.url).hostname)
    ).length || 0;

  const externalLinks =
    seoData.links?.filter(
      (link) =>
        !link.href.startsWith("/") &&
        !link.href.includes(new URL(seoData.url).hostname)
    ).length || 0;

  // Calculate overall technical score
  const technicalScore = Math.round(
    sslScore * 0.2 +
      urlStructureScore * 0.2 +
      pageSpeedScore * 0.3 +
      (mobileOptimized ? 100 : 0) * 0.15 +
      (hasSchemaMarkup ? 100 : 0) * 0.1 +
      (internalLinks > 0 ? Math.min(100, internalLinks * 5) : 0) * 0.05
  );

  const positiveFeedback = [];
  const negativeFeedback = [];

  // SSL feedback
  if (sslScore === 100) {
    positiveFeedback.push(
      "Site uses HTTPS, which is essential for SEO and user trust."
    );
  } else {
    negativeFeedback.push(
      "Site does not use HTTPS. SSL certificates are crucial for SEO and user security."
    );
  }

  // URL structure feedback
  if (urlStructureScore >= 80) {
    positiveFeedback.push("URL structure is clean and SEO-friendly.");
  } else if (urlStructureScore >= 60) {
    negativeFeedback.push("URL structure could be improved for better SEO.");
  } else {
    negativeFeedback.push(
      "URL structure needs significant improvement for SEO."
    );
  }

  // Mobile optimization feedback
  if (mobileOptimized) {
    positiveFeedback.push("Site appears to be mobile-optimized.");
  } else {
    negativeFeedback.push(
      "Site may not be properly optimized for mobile devices."
    );
  }

  // Schema markup feedback
  if (hasSchemaMarkup) {
    positiveFeedback.push(
      "Site uses structured data markup, which helps search engines understand content."
    );
  } else {
    negativeFeedback.push(
      "Consider adding structured data markup to help search engines understand your content."
    );
  }

  // Page speed feedback
  if (pageSpeedScore >= 90) {
    positiveFeedback.push(
      "Page speed is excellent, which positively impacts SEO and user experience."
    );
  } else if (pageSpeedScore >= 70) {
    negativeFeedback.push(
      "Page speed is good but could be improved for better SEO performance."
    );
  } else {
    negativeFeedback.push(
      "Page speed needs improvement as it significantly impacts SEO and user experience."
    );
  }

  // Links feedback
  if (internalLinks > 5) {
    positiveFeedback.push(
      "Good internal linking structure helps with SEO and user navigation."
    );
  } else if (internalLinks === 0) {
    negativeFeedback.push(
      "No internal links found. Internal linking is important for SEO and user experience."
    );
  }

  return {
    score: Math.min(technicalScore, SCORE_THRESHOLDS.technical.optimalScore),
    maxScore: SCORE_THRESHOLDS.technical.optimalScore,
    positiveFeedback,
    negativeFeedback,
  };
};

// Evaluate the SEO score and feedback for the title
const evaluateTitle = (title: string, content: string): SEODetail => {
  // If the title is missing, return a score of 0 and appropriate feedback
  if (!title) {
    return {
      score: 0,
      maxScore: SCORE_THRESHOLDS.title.optimalScore,
      positiveFeedback: [],
      negativeFeedback: [FEEDBACK_MESSAGES.title.negative.missing],
    };
  }

  // Get the optimal score and suboptimal score thresholds for the title
  const { min, max, optimalScore, suboptimalScore } = SCORE_THRESHOLDS.title;

  // Calculate the score based on the length deviation from the optimal range
  const { score: lengthScore, feedback } = calculateDeviationScore(
    title.length,
    {
      min,
      max,
      optimalScore,
      suboptimalScore,
    }
  );

  // Calculate the semantic relevance of the title to the content
  const semanticRelevance = calculateSemanticRelevance(title, content);

  // Check if the title is semantically relevant based on a threshold
  const isSemanticRelevant = semanticRelevance > 0.3;

  // Assign a semantic score based on relevance
  const semanticScore = isSemanticRelevant ? optimalScore : suboptimalScore;

  // Calculate the weighted score combining length score and semantic score
  const weightedScore = lengthScore * 0.4 + semanticScore * 0.6;

  // Round the weighted score and ensure it doesn't exceed the maximum possible score
  const finalScore = Math.min(Math.round(weightedScore), optimalScore);

  const positiveFeedback = [];
  const negativeFeedback = [];

  // Provide positive feedback if the title length is within the optimal range
  if (title.length >= min && title.length <= max)
    positiveFeedback.push(FEEDBACK_MESSAGES.title.positive.optimalLength);
  else negativeFeedback.push(FEEDBACK_MESSAGES.title.negative.length);

  // Provide positive feedback if the title is semantically relevant
  if (isSemanticRelevant)
    positiveFeedback.push(FEEDBACK_MESSAGES.title.positive.optimalSemantic);
  else negativeFeedback.push(FEEDBACK_MESSAGES.title.negative.relevance);

  // Provide negative feedback if the title length exceeds the maximum
  if (title.length > max)
    negativeFeedback.push(FEEDBACK_MESSAGES.title.negative.truncation);

  // Return the final score, maximum score, and feedback
  return {
    score: finalScore,
    maxScore: optimalScore,
    positiveFeedback,
    negativeFeedback,
  };
};

// Evaluate the SEO score and feedback for the meta description
const evaluateMetaDescription = (
  metaDescription: string,
  keywords: string[]
): SEODetail => {
  // If the meta description is missing, return a score of 0 and appropriate feedback
  if (!metaDescription) {
    return {
      score: 0,
      maxScore: SCORE_THRESHOLDS.metaDescription.optimalScore,
      positiveFeedback: [],
      negativeFeedback: [FEEDBACK_MESSAGES.metaDescription.negative.missing],
    };
  }

  // Get the optimal score and suboptimal score thresholds for the meta description
  const { min, max, optimalScore, suboptimalScore } =
    SCORE_THRESHOLDS.metaDescription;

  // Check if any of the provided keywords are present in the meta description (case-insensitive)
  const keywordPresence = keywords?.some((kw) =>
    metaDescription.toLowerCase().includes(kw.toLowerCase())
  );

  // Calculate the score based on the length deviation from the optimal range
  const { score, feedback } = calculateDeviationScore(metaDescription.length, {
    min,
    max,
    optimalScore,
    suboptimalScore,
  });

  // Provide positive feedback if keywords are present in the meta description
  const positiveFeedback = keywordPresence
    ? [FEEDBACK_MESSAGES.metaDescription.positive.optimal]
    : [];

  // Provide negative feedback if keywords are missing from the meta description
  const negativeFeedback = keywordPresence
    ? []
    : [FEEDBACK_MESSAGES.metaDescription.negative.keywords];

  // Provide negative feedback if the meta description length is outside the optimal range
  if (metaDescription.length < min || metaDescription.length > max)
    negativeFeedback.push(FEEDBACK_MESSAGES.metaDescription.negative.length);

  // Provide negative feedback if the meta description length exceeds the maximum
  if (metaDescription.length > max)
    negativeFeedback.push(
      FEEDBACK_MESSAGES.metaDescription.negative.truncation
    );

  // Return the score, maximum score, and feedback
  return { score, maxScore: optimalScore, positiveFeedback, negativeFeedback };
};

// Evaluate the SEO score and feedback for images
const evaluateImages = (images: { src: string; alt: string }[]): SEODetail => {
  // If there are no images, return a score of 0 and appropriate feedback
  if (!images.length) {
    return {
      score: 0,
      maxScore: SCORE_THRESHOLDS.images.optimalScore,
      positiveFeedback: [],
      negativeFeedback: [FEEDBACK_MESSAGES.images.negative.noImages],
    };
  }

  // Filter images that have meaningful alt text (not just placeholder text)
  const imagesWithAltText = images.filter((img) => {
    const alt = img.alt?.trim();
    return (
      alt &&
      alt.length > 2 &&
      !alt.toLowerCase().match(/^(image|img|photo|picture|placeholder)$/)
    );
  });

  // Calculate the score based on the proportion of images with meaningful alt text
  const score = Math.round(
    (imagesWithAltText.length / images.length) *
      SCORE_THRESHOLDS.images.optimalScore
  );

  // Provide positive feedback if all images have alt text
  const positiveFeedback =
    imagesWithAltText.length === images.length
      ? [FEEDBACK_MESSAGES.images.positive.correct]
      : [];

  // Provide negative feedback if some images lack meaningful alt text
  const negativeFeedback =
    imagesWithAltText.length === images.length
      ? []
      : [
          FEEDBACK_MESSAGES.images.negative.someImages,
          FEEDBACK_MESSAGES.images.negative.altText,
          "Alt text should be descriptive and meaningful, not just placeholder words.",
        ];

  // Return the score, maximum score, and feedback
  return {
    score,
    maxScore: SCORE_THRESHOLDS.images.optimalScore,
    positiveFeedback,
    negativeFeedback,
  };
};

// Evaluate the SEO score and feedback for headings
const evaluateHeadings = (
  headings: Record<string, string[]>,
  keywords: string[]
): SEODetail => {
  // Extract the heading levels and sort them
  const levels = Object.keys(headings)
    .map((level) => parseInt(level.replace("h", ""), 10))
    .sort();

  // Check if there's an H1 tag (required for proper SEO)
  const hasH1 = levels.includes(1);

  // Check if the headings follow a hierarchical structure
  // Allow valid HTML structures: H1 → H2 → H3, H1 → H3, etc.
  const hierarchical =
    hasH1 &&
    levels.every((level, i, arr) => {
      if (i === 0) return true; // First level is always valid
      // Allow skipping levels (H1 → H3 is valid) but not going backwards
      return level >= arr[i - 1] || level === arr[i - 1] + 1;
    });

  // Check if any of the provided keywords are present in the headings
  // If no keywords provided, extract potential keywords from title/content
  let keywordsToCheck = keywords;

  if (!keywords || keywords.length === 0) {
    // Extract potential keywords from the first heading (usually H1)
    const firstHeading = Object.values(headings).flat()[0] || "";
    if (firstHeading) {
      // Extract meaningful words (longer than 3 characters, not common words)
      const commonWords = [
        "the",
        "and",
        "for",
        "with",
        "from",
        "this",
        "that",
        "are",
        "you",
        "your",
        "get",
        "every",
        "full",
        "bundle",
      ];
      keywordsToCheck = firstHeading
        .toLowerCase()
        .split(/\s+/)
        .filter((word) => word.length > 3 && !commonWords.includes(word))
        .slice(0, 3); // Take first 3 meaningful words
    }
  }

  const optimizedForKeywords =
    keywordsToCheck && keywordsToCheck.length > 0
      ? keywordsToCheck.some((keyword) =>
          Object.values(headings)
            .flat()
            .some((heading) =>
              heading.toLowerCase().includes(keyword.toLowerCase())
            )
        )
      : true; // If still no keywords, consider this requirement met

  // Calculate score based on multiple factors
  let score = 0;
  const positiveFeedback = [];
  const negativeFeedback = [];

  // H1 presence (most important)
  if (hasH1) {
    score += 2;
    positiveFeedback.push(
      "Page has an H1 tag, which is essential for SEO structure."
    );
  } else {
    negativeFeedback.push(
      "Missing H1 tag. Every page should have exactly one H1 tag for proper SEO structure."
    );
  }

  // Hierarchical structure
  if (hierarchical) {
    score += 2;
    positiveFeedback.push("Headings follow a proper hierarchical structure.");
  } else if (hasH1) {
    negativeFeedback.push(
      "Headings should follow a logical hierarchy (H1 > H2 > H3). Improve heading structure for better SEO and readability."
    );
  }

  // Keyword optimization
  if (keywordsToCheck && keywordsToCheck.length > 0) {
    if (optimizedForKeywords) {
      score += 1;
      if (keywords && keywords.length > 0) {
        positiveFeedback.push(
          "Headings include relevant keywords, which helps with SEO."
        );
      } else {
        positiveFeedback.push(
          "Headings contain meaningful keywords that enhance SEO value."
        );
      }
    } else {
      if (keywords && keywords.length > 0) {
        negativeFeedback.push(
          "Headings do not include primary keywords. Incorporate relevant keywords in headings to improve SEO."
        );
      } else {
        negativeFeedback.push(
          "Consider adding more descriptive keywords to headings to improve SEO relevance."
        );
      }
    }
  }

  // Ensure score doesn't exceed maximum
  score = Math.min(score, SCORE_THRESHOLDS.headings.optimalScore);

  // If no headings at all
  if (levels.length === 0) {
    score = 0;
    negativeFeedback.push(
      "No headings found. Using proper heading structure can enhance SEO and improve content organization."
    );
  }

  return {
    score,
    maxScore: SCORE_THRESHOLDS.headings.optimalScore,
    positiveFeedback,
    negativeFeedback,
  };
};

// Evaluate the SEO score and feedback for keywords
const evaluateKeywords = (content: string, keywords: string[]): SEODetail => {
  // If there are no keywords provided, return a score of 0 and appropriate feedback
  if (!keywords || keywords.length === 0) {
    return {
      score: 0,
      maxScore: SCORE_THRESHOLDS.keywords.optimalScore,
      positiveFeedback: [],
      negativeFeedback: [FEEDBACK_MESSAGES.keywords.negative.missing],
    };
  }

  // Count the number of words in the content
  const contentWords = content.split(/\s+/).length;

  // Count the number of keyword instances in the content
  const keywordInstances = keywords.reduce((acc, keyword) => {
    // First try exact word boundary matches
    const exactMatches = (
      content.match(new RegExp(`\\b${keyword}\\b`, "gi")) || []
    ).length;

    // Only use fuzzy matching if no exact matches found and keyword is longer than 3 characters
    const fuzzyMatches =
      exactMatches === 0 && keyword.length > 3
        ? content
            .split(/\s+/)
            .filter(
              (word) =>
                levenshteinDistance(
                  word.toLowerCase(),
                  keyword.toLowerCase()
                ) <= 1
            ).length
        : 0;

    return acc + exactMatches + fuzzyMatches;
  }, 0);

  // Calculate the keyword density as a percentage
  const keywordDensity = (keywordInstances / contentWords) * 100;

  let positiveFeedback = [],
    negativeFeedback = [],
    score;

  // Provide negative feedback and a suboptimal score if the keyword density is too high
  if (keywordDensity > SCORE_THRESHOLDS.keywords.excessiveDensity) {
    negativeFeedback = [
      FEEDBACK_MESSAGES.keywords.negative.density,
      FEEDBACK_MESSAGES.keywords.negative.stuffing,
    ];
    score = SCORE_THRESHOLDS.keywords.suboptimalScore;
  }
  // Provide positive feedback and an optimal score if the keyword density is within the optimal range
  else if (keywordDensity >= SCORE_THRESHOLDS.keywords.optimalDensity) {
    positiveFeedback = [FEEDBACK_MESSAGES.keywords.positive.optimal];
    score = SCORE_THRESHOLDS.keywords.optimalScore;
  }
  // Provide negative feedback and a suboptimal score if the keyword density is too low
  else {
    negativeFeedback = [
      FEEDBACK_MESSAGES.keywords.negative.underused,
      FEEDBACK_MESSAGES.keywords.negative.incorporation,
    ];
    score = SCORE_THRESHOLDS.keywords.suboptimalScore;
  }

  // Return the score, maximum score, and feedback
  return {
    score,
    maxScore: SCORE_THRESHOLDS.keywords.optimalScore,
    positiveFeedback,
    negativeFeedback,
  };
};

// Calculate weighted SEO score based on importance of each metric
const calculateWeightedScore = (details: SEODetails): number => {
  const weightedScore =
    (details.title.score / details.title.maxScore) * SEO_WEIGHTS.title * 100 +
    (details.metaDescription.score / details.metaDescription.maxScore) *
      SEO_WEIGHTS.metaDescription *
      100 +
    (details.images.score / details.images.maxScore) *
      SEO_WEIGHTS.images *
      100 +
    (details.headings.score / details.headings.maxScore) *
      SEO_WEIGHTS.headings *
      100 +
    (details.keywords.score / details.keywords.maxScore) *
      SEO_WEIGHTS.keywords *
      100 +
    (details.technical.score / details.technical.maxScore) *
      SEO_WEIGHTS.technical *
      100;

  return Math.round(weightedScore);
};

export const evaluateAll = (
  dataArray: SEOData[],
  webVitals?: any
): SEOFeedback[] =>
  dataArray.map((data) => {
    // Safely parse keywords with proper validation
    const keywordArray = data.keywords
      ? data.keywords
          .split(",")
          .map((k) => k.trim())
          .filter((k) => k.length > 0)
      : [];

    // Validate content is not empty or too short
    const hasValidContent = data.content && data.content.trim().length > 50;
    const details: SEODetails = {
      title: evaluateTitle(data.title || "", data.content || ""),
      metaDescription: evaluateMetaDescription(
        data.metaDescription || "",
        keywordArray
      ),
      images: evaluateImages(data.images || []),
      headings: evaluateHeadings(data.headings || {}, keywordArray),
      keywords: hasValidContent
        ? evaluateKeywords(data.content, keywordArray)
        : {
            score: 0,
            maxScore: SCORE_THRESHOLDS.keywords.optimalScore,
            positiveFeedback: [],
            negativeFeedback: [
              "Content is too short for meaningful keyword analysis. Minimum 50 characters required.",
            ],
          },
      technical: evaluateTechnicalSEO(data, webVitals),
    };

    // Calculate both traditional and weighted scores
    const scores = Object.values(details).map((detail) => detail.score);
    const maxScores = Object.values(details).map((detail) => detail.maxScore);
    const weightedScore = calculateWeightedScore(details);

    return {
      score: scores.reduce((a, b) => a + b, 0),
      totalPossibleScore: maxScores.reduce((a, b) => a + b, 0),
      weightedScore,
      details,
      url: data.url,
      rawData: data,
    };
  });
