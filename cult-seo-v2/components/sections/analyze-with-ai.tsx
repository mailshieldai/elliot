"use client";

import { motion } from "motion/react";
import React, { useState } from "react";
import { StarsIcon, Copy } from "lucide-react";

import {
  Card,
  CardTitle,
  CardHeader,
  CardContent,
  CardDescription,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/loading-spinner";
import { Button, LoadingButton } from "@/components/ui/button";

import { SEODiff } from "../../app/actions";

import { cn } from "@/lib/utils";
import { getIcon } from "../ui/icons";
import { toast } from "sonner";
import { SEOComparisonCard } from "../ui/seo-comparison-card";
import { Countdown } from "../ui/countdown";
import { Tooltip, TooltipContent, TooltipTrigger } from "../ui/tooltip";

interface Props {
  seoData: any;
}

const buttonCopy = {
  idle: "Analyze with AI",
  loading: <Spinner size={20} color="rgba(0, 0, 0, 0.65)" />,
  success: "Success!",
  error: "Must use valid URL!",
} as const;

export function AnalyzeWithAISection({ seoData }: Props) {
  const [generation, setGeneration] = useState<SEODiff | null>(null);
  const [status, setStatus] = useState<
    "idle" | "loading" | "error" | "success"
  >("idle");
  const [error, setError] = useState<string | null>(null);

  const getErrorMessage = (err: unknown): string => {
    if (err instanceof Error) {
      if (err.message.includes("fetch")) {
        return "Unable to connect to the AI analysis service. Please try again later.";
      }
      if (err.message.includes("JSON")) {
        return "The AI analysis service returned an unexpected response. Please try again.";
      }
      return `AI analysis failed: ${err.message}`;
    }
    return "An unexpected error occurred during AI analysis. Please try again.";
  };

  const handleClick = async () => {
    setStatus("loading");
    setError(null);

    const baseUrl = `${window.location.protocol}//${window.location.host}`;

    try {
      const apiUrl = `${baseUrl}/api/ai-analyze`;

      const response = await fetch(apiUrl, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          seoFeedback: seoData.seoFeedback,
          allSeoData: seoData.allSeoData,
        }),
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(
          `API Error ${response.status}: ${errorText || response.statusText}`
        );
      }

      const data: SEODiff = await response.json();
      setGeneration(data);
    } catch (err) {
      console.error("Failed to improve SEO:", err);
      setError(getErrorMessage(err));
      setStatus("error");
      return;
    }

    setStatus("success");
  };

  return (
    <div className="max-w-5xl mx-auto p-2">
      <Card className="w-full relative overflow-hidden bg-base-900 shadow-inner-shadow lg:min-w-[200px]">
        {!generation ? (
          <CardHeader className="px-6 pt-3  pb-0 flex items-center justify-between ">
            <CardTitle className="text-lg leading-6 font-medium text-base-200">
              <StarsIcon className="fill-cyan-light/40 stroke-cyan-light stroke-1" />
            </CardTitle>
            <LoadingButton
              buttonCopy={buttonCopy}
              status={status}
              className="bg-gradient-to-b from-cyan-light to-cyan "
              onClick={handleClick}
              title="Improve SEO"
            />
            {status === "loading" ? (
              <div className="flex flex-col items-center justify-center space-y-2 mt-2">
                <Countdown
                  loading={status === "loading"}
                  className=" w-fit mx-auto"
                />
                <CardDescription className="mt-2 text-muted-foreground text-xs">
                  Typically takes 40-60 seconds to complete
                </CardDescription>
              </div>
            ) : null}
          </CardHeader>
        ) : null}

        <CardContent className="px-2">
          {generation && (
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5 }}
            >
              <SEODataCard
                originalData={generation.originalData}
                improvedData={generation.improvedData}
              >
                {status === "loading" && (
                  <motion.div
                    className="mt-4"
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    transition={{ duration: 0.5 }}
                  >
                    <Skeleton className="h-6 mb-2" />
                    <Skeleton className="h-6 mb-2" />
                    <Skeleton className="h-6 mb-2" />
                    <Skeleton className="h-6 mb-2" />
                    <Skeleton className="h-6 mb-2" />
                  </motion.div>
                )}

                {error && (
                  <motion.div
                    className="mt-4"
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    transition={{ duration: 0.5 }}
                  >
                    <p className="text-red-500">{error}</p>
                    <Button onClick={handleClick}>Retry</Button>
                  </motion.div>
                )}
              </SEODataCard>
            </motion.div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

const SEODataCard: React.FC<SEODiff> = ({
  originalData,
  improvedData,
  children,
}) => {
  const hasChanges = (original: string, improved: string) =>
    original !== improved && improved?.length >= 1;

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text).then(
      () => {
        toast.success("Text copied to clipboard");
      },
      (err) => {
        toast.error("Could not copy text: ", err);
      }
    );
  };

  const renderMetaInformation = () => (
    <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
        {hasChanges(originalData.title, improvedData.title) && (
          <SEOComparisonCard
            icon="title"
            title="Title"
            currentValue={originalData.title}
            improvedValue={improvedData.title}
            currentLabel="Old"
            improvedLabel="New"
            index={0}
          />
        )}

        {hasChanges(originalData.keywords, improvedData.keywords) && (
          <SEOComparisonCard
            icon="keywords"
            title="Keywords"
            currentValue={originalData.keywords}
            improvedValue={improvedData.keywords}
            currentLabel="Old"
            improvedLabel="New"
            index={1}
          />
        )}

        {hasChanges(
          originalData.metaDescription,
          improvedData.metaDescription
        ) && (
          <SEOComparisonCard
            icon="metaDescription"
            title="Meta Description"
            currentValue={originalData.metaDescription}
            improvedValue={improvedData.metaDescription}
            currentLabel="Old"
            improvedLabel="New"
            index={2}
            className={cn(
              hasChanges(originalData.title, improvedData.title) &&
                hasChanges(originalData.keywords, improvedData.keywords)
                ? "md:col-span-2"
                : "col-span-1"
            )}
          />
        )}
      </div>
    </section>
  );

  const renderContentOptimization = () => {
    if (!improvedData.contentOptimization) return null;

    const {
      suggestedLength,
      readabilityScore,
      paragraphStructure,
      callToAction,
    } = improvedData.contentOptimization;

    return (
      <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
        <div className="space-y-2">
          {/* Content Analysis and CTA Row */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
            <motion.div
              className="rounded-[9px] px-px pb-px shadow-inner-shadow bg-base-900 w-full"
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5 }}
            >
              <CardHeader className="flex items-center pt-3 pb-0 flex-row">
                <span className="mt-1">{getIcon("content")}</span>
                <CardTitle className="ml-2">Content Analysis</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-col gap-2 justify-center pb-1 pl-3 pr-1">
                <div className="text-base-200 flex flex-col pr-2 gap-0  ">
                  <span className="text-green-light text-[10px] bg-black/40 w-[7rem] px-0.5 py-0.5 rounded-t-sm text-center">
                    Length
                  </span>
                  <div className="text-sm pr-3 gap-1 bg-black/40 rounded-b-lg rounded-r-lg py-2 px-2">
                    {suggestedLength}
                  </div>
                </div>
                <div className="text-base-200 flex flex-col pr-2 gap-0  ">
                  <span className="text-green-light text-[10px] bg-black/40 w-[7rem] px-0.5 py-0.5 rounded-t-sm text-center">
                    Readability
                  </span>
                  <div className="text-sm pr-3 gap-1 bg-black/40 rounded-b-lg rounded-r-lg py-2 px-2">
                    {readabilityScore}/10
                  </div>
                </div>
              </CardContent>
            </motion.div>

            <SEOComparisonCard
              icon="cta"
              title="Call to Action"
              currentValue=""
              improvedValue={callToAction}
              currentLabel=""
              improvedLabel="Suggested"
              index={1}
            />
          </div>

          {/* Paragraph Structure Recommendations */}
          {paragraphStructure && paragraphStructure.length > 0 && (
            <motion.div
              className="rounded-[9px] px-px pb-px shadow-inner-shadow bg-base-900 w-full"
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: 0.1 }}
            >
              <CardHeader className="flex items-center pt-3 pb-0 flex-row">
                <span className="mt-1">{getIcon("structure")}</span>
                <CardTitle className="ml-2">Paragraph Structure</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-col gap-2 justify-center pb-1 pl-3 pr-1">
                <div className="text-base-200 flex flex-col pr-2 gap-0  ">
                  <span className="text-green-light text-[10px] bg-black/40 w-[7rem] px-0.5 py-0.5 rounded-t-sm text-center">
                    Recommendations
                  </span>
                  <div className="text-sm pr-3 gap-1 bg-black/40 rounded-b-lg rounded-r-lg py-2 px-2">
                    {paragraphStructure.map((recommendation, index) => (
                      <div key={index} className="mb-2 last:mb-0">
                        <div className="flex items-start gap-2">
                          <span className="text-green-light text-xs font-bold mt-0.5">
                            {index + 1}.
                          </span>
                          <span className="text-sm leading-relaxed">
                            {recommendation}
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </CardContent>
            </motion.div>
          )}
        </div>
      </section>
    );
  };

  const renderImageOptimization = () => {
    if (!improvedData.imageOptimization) return null;

    const { improvedAltTexts, optimizationTips } =
      improvedData.imageOptimization;

    return (
      <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 pt-2 rounded-xl">
        <div className="space-y-2">
          {/* Image Alt Text Improvements */}
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2">
            {improvedAltTexts.map((image, index) => (
              <SEOComparisonCard
                key={index}
                icon="image"
                title="Image Alt Text"
                currentValue={image.currentAlt || "No alt text"}
                improvedValue={image.improvedAlt}
                currentLabel="Current"
                improvedLabel="Improved"
                index={index}
                className="h-48"
              />
            ))}
          </div>

          {/* Optimization Tips */}
          {optimizationTips && optimizationTips.length > 0 && (
            <motion.div
              className="rounded-[9px] px-px pb-px shadow-inner-shadow bg-base-900 w-full"
              initial={{ opacity: 0, y: 10 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: 0.1 }}
            >
              <CardHeader className="flex items-center pt-3 pb-0 flex-row">
                <span className="mt-1">{getIcon("optimization")}</span>
                <CardTitle className="ml-2">Image Optimization Tips</CardTitle>
              </CardHeader>
              <CardContent className="flex flex-col gap-2 justify-center pb-1 pl-3 pr-1">
                <div className="text-base-200 flex flex-col pr-2 gap-0">
                  <span className="text-green-light text-[10px] bg-black/40 w-[7rem] px-0.5 py-0.5 rounded-t-sm text-center">
                    Recommendations
                  </span>
                  <div className="text-sm pr-3 gap-1 bg-black/40 rounded-b-lg rounded-r-lg py-2 px-2">
                    {optimizationTips.map((tip, index) => (
                      <div key={index} className="mb-2 last:mb-0">
                        <div className="flex items-center pr-8 gap-2">
                          <span className="text-green-light text-xs font-bold mt-0.5">
                            {index + 1}.
                          </span>
                          <p className="text-xs leading-relaxed text-pretty">
                            {tip}
                          </p>
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
              </CardContent>
            </motion.div>
          )}
        </div>
      </section>
    );
  };

  const renderTechnicalSEO = () => {
    if (!improvedData.technicalSEO) return null;

    const { urlStructure, internalLinking, schemaMarkup } =
      improvedData.technicalSEO;

    return (
      <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
        <div className="space-y-2">
          <SEOComparisonCard
            icon="url"
            title="URL Structure"
            currentValue=""
            improvedValue={urlStructure}
            currentLabel=""
            improvedLabel="Suggestion"
            index={0}
          />

          {internalLinking.length > 0 && (
            <SEOComparisonCard
              icon="link"
              title="Internal Linking"
              currentValue=""
              improvedValue={internalLinking
                .map((link) => `• ${link}`)
                .join("\n")}
              currentLabel=""
              improvedLabel="Suggestions"
              index={1}
            />
          )}

          {schemaMarkup.length > 0 && (
            <SEOComparisonCard
              icon="schema"
              title="Schema Markup"
              currentValue=""
              improvedValue={schemaMarkup
                .map((schema) => `• ${schema}`)
                .join("\n")}
              currentLabel=""
              improvedLabel="Recommended"
              index={2}
            />
          )}
        </div>
      </section>
    );
  };

  const renderSocialMedia = () => {
    if (!improvedData.socialMedia) return null;

    const { enhancedOpenGraph, twitterCard } = improvedData.socialMedia;

    return (
      <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
          <SEOComparisonCard
            icon="social"
            title="Open Graph"
            currentValue={originalData.openGraph.title}
            improvedValue={enhancedOpenGraph.title}
            currentLabel="Current"
            improvedLabel="Enhanced"
            index={0}
          />

          <SEOComparisonCard
            icon="twitter"
            title="Twitter Card"
            currentValue=""
            improvedValue={twitterCard.title}
            currentLabel=""
            improvedLabel="Enhanced"
            index={1}
          />
        </div>
      </section>
    );
  };

  const renderContentSuggestions = () => {
    if (!improvedData.contentSuggestions) return null;

    const { faqSuggestions, relatedTopics, contentGaps } =
      improvedData.contentSuggestions;

    return (
      <section className="bg-gradient-to-t from-base-950 via-base-875 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
        <div className="space-y-2">
          {faqSuggestions.length > 0 && (
            <SEOComparisonCard
              icon="faq"
              title="FAQ Suggestions"
              currentValue=""
              improvedValue={faqSuggestions.map((faq) => `• ${faq}`).join("\n")}
              currentLabel=""
              improvedLabel="Questions"
              index={0}
            />
          )}

          {relatedTopics.length > 0 && (
            <SEOComparisonCard
              icon="topics"
              title="Related Topics"
              currentValue=""
              improvedValue={relatedTopics
                .map((topic) => `• ${topic}`)
                .join("\n")}
              currentLabel=""
              improvedLabel="Topics"
              index={1}
            />
          )}

          {contentGaps.length > 0 && (
            <SEOComparisonCard
              icon="gaps"
              title="Content Gaps"
              currentValue=""
              improvedValue={contentGaps.map((gap) => `• ${gap}`).join("\n")}
              currentLabel=""
              improvedLabel="Missing"
              index={2}
            />
          )}
        </div>
      </section>
    );
  };

  const renderHeadings = () => (
    <section className="bg-gradient-to-t from-base-975 via-base-950 to-base-975 shadow-inner-shadow px-2 py-2 rounded-lg">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2">
        {Object.entries(originalData.headings).map(([tag, originalHeadings]) =>
          originalHeadings.map((heading, index) => {
            const headingsForTag = improvedData.headings[tag];
            const improvedHeading = headingsForTag
              ? headingsForTag[index]
              : undefined;

            return (
              headingsForTag &&
              improvedHeading !== undefined &&
              hasChanges(heading, improvedHeading) && (
                <SEOComparisonCard
                  key={`${tag}-${index}`}
                  icon="headings"
                  title={`${tag.toUpperCase()}`}
                  currentValue={heading}
                  improvedValue={improvedHeading}
                  currentLabel="Old"
                  improvedLabel="New"
                  index={index}
                />
              )
            );
          })
        )}
      </div>
    </section>
  );

  return (
    <div className="w-full rounded-[10px] overflow-hidden">
      <div className="px-6 py-5 flex flex-col items-center justify-between">
        <CardTitle className="text-lg leading-6 font-medium text-base-200">
          SEO Improvements
        </CardTitle>
        <CardDescription>AI generated SEO recommendations</CardDescription>
        {/* ADD COPY BUTTON TO COPY ALL RECOMMENDATIONS */}
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              // variant="ghost"
              onClick={() => copyToClipboard(JSON.stringify(improvedData))}
              className="absolute top-2 right-2 rounded-tr-[15px]"
            >
              <Copy className="size-5" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>Copy All Recommendations</TooltipContent>
        </Tooltip>
      </div>
      {children}
      <CardContent className="p-1 space-y-3">
        <div>
          <div className="flex items-center gap-2 mb-4">
            {getIcon("title")}
            <h3 className="text-md font-semibold text-base-500">
              Meta Information
            </h3>
          </div>
          {renderMetaInformation()}
        </div>

        {improvedData.contentOptimization && (
          <div>
            <div className="flex items-center gap-2 mb-4">
              {getIcon("content")}
              <h3 className="text-md font-semibold text-base-500">
                Content Optimization
              </h3>
            </div>
            {renderContentOptimization()}
          </div>
        )}

        {improvedData.imageOptimization && (
          <div>
            <div className="flex items-center gap-2 mb-4">
              {getIcon("image")}
              <h3 className="text-md font-semibold text-base-500">
                Image Optimization
              </h3>
            </div>
            {renderImageOptimization()}
          </div>
        )}

        {improvedData.technicalSEO && (
          <div>
            <div className="flex items-center gap-2 mb-4">
              {getIcon("technical")}
              <h3 className="text-md font-semibold text-base-500">
                Technical SEO
              </h3>
            </div>
            {renderTechnicalSEO()}
          </div>
        )}

        {improvedData.socialMedia && (
          <div>
            <div className="flex items-center gap-2 mb-4">
              {getIcon("social")}
              <h3 className="text-md font-semibold text-base-500">
                Social Media
              </h3>
            </div>
            {renderSocialMedia()}
          </div>
        )}

        {improvedData.contentSuggestions && (
          <div>
            <div className="flex items-center gap-2 mb-4">
              {getIcon("suggestions")}
              <h3 className="text-md font-semibold text-base-500">
                Content Strategy
              </h3>
            </div>
            {renderContentSuggestions()}
          </div>
        )}

        <div>
          <div className="flex items-center gap-2 mb-4">
            {getIcon("headings")}
            <h3 className="text-md font-semibold text-base-500">Headings</h3>
          </div>
          {renderHeadings()}
        </div>
      </CardContent>
    </div>
  );
};
