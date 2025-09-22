// Specialized prompts for different SEO aspects
export const createBasicSEOPrompt = (originalData: object): string => {
  return `
  You are an expert SEO specialist focused on basic on-page optimization. Analyze and improve the fundamental SEO elements of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Guidelines:
  - **Title**: 50-60 characters, includes primary keywords, compelling and clear
  - **Meta Description**: 120-160 characters, includes keywords, compelling call-to-action
  - **Keywords**: 3-5 primary keywords, natural integration, avoid stuffing
  - **Headings**: Logical hierarchy (H1 > H2 > H3), keyword-rich, descriptive

  Only provide improvements if the current versions can be significantly enhanced. Focus on search engine optimization and click-through rate improvements.
  `.trim();
};

export const createContentOptimizationPrompt = (
  originalData: object
): string => {
  return `
  You are a content marketing expert specializing in content optimization and user engagement. Analyze the content quality and structure of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Analysis Focus:
  - Content length optimization for the topic and audience
  - Readability assessment (sentence structure, vocabulary, flow)
  - Paragraph structure and organization
  - Call-to-action effectiveness and placement

  Provide specific, actionable recommendations to improve content engagement and user experience. Consider the target audience and content purpose.
  `.trim();
};

export const createImageOptimizationPrompt = (originalData: object): string => {
  return `
  You are an accessibility and SEO expert specializing in image optimization. Review and improve the image elements of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Focus Areas:
  - Alt text quality and SEO value
  - Image accessibility compliance
  - SEO optimization opportunities
  - General image optimization best practices

  Provide improved alt texts for all images and general optimization recommendations. Consider both accessibility and SEO benefits.
  `.trim();
};

export const createTechnicalSEOPrompt = (originalData: object): string => {
  return `
  You are a technical SEO expert specializing in website architecture and search engine optimization. Analyze the technical aspects of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Technical Analysis:
  - URL structure and optimization
  - Internal linking opportunities and strategy
  - Schema markup recommendations
  - Technical SEO best practices

  Provide specific technical recommendations that will improve search engine crawling, indexing, and ranking potential.
  `.trim();
};

export const createSocialMediaPrompt = (originalData: object): string => {
  return `
  You are a social media marketing expert specializing in social sharing optimization. Enhance the social media presence of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Social Media Optimization:
  - Open Graph title and description optimization
  - Twitter card content enhancement
  - Social sharing appeal and engagement
  - Platform-specific best practices

  Create compelling social media content that will increase click-through rates and engagement when shared on social platforms.
  `.trim();
};

export const createContentStrategyPrompt = (originalData: object): string => {
  return `
  You are a content strategy expert specializing in comprehensive content planning and gap analysis. Analyze the content strategy of this website.

  # Website Data:
  ${JSON.stringify(originalData, null, 2).trim()}

  # Content Strategy Analysis:
  - FAQ questions that would add value and capture long-tail keywords
  - Related topics to cover for comprehensive content coverage
  - Content gaps that should be filled to improve topical authority
  - Content expansion opportunities

  Provide strategic content recommendations that will improve topical authority, user engagement, and search visibility.
  `.trim();
};

// Legacy function for backward compatibility
export const createPrompt = (originalData: object): string => {
  return createBasicSEOPrompt(originalData);
};
