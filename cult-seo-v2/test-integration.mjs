/**
 * Integration Test for SEO Analysis System
 * Tests the complete SEO evaluation pipeline using Lexington Themes website
 * This test uses the existing API endpoints to validate the system
 */

const testUrl = 'https://lexingtonthemes.com/';

async function runIntegrationTest() {
  console.log('🚀 Starting SEO Integration Test for Lexington Themes');
  console.log('=' .repeat(60));
  
  try {
    // Step 1: Test the API endpoint
    console.log('\n📡 Step 1: Testing API endpoint...');
    const startTime = Date.now();
    
    const response = await fetch('http://localhost:3000/api/process-url', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ url: testUrl })
    });
    
    if (!response.ok) {
      throw new Error(`API request failed: ${response.status} ${response.statusText}`);
    }
    
    const data = await response.json();
    const apiTime = Date.now() - startTime;
    
    console.log(`✅ API call completed in ${apiTime}ms`);
    
    // Step 2: Validate response structure
    console.log('\n📋 Step 2: Validating Response Structure');
    console.log('-'.repeat(40));
    
    if (!data.seoFeedback || !Array.isArray(data.seoFeedback)) {
      throw new Error('Invalid response: missing or invalid seoFeedback');
    }
    
    if (!data.allSeoData || !Array.isArray(data.allSeoData)) {
      throw new Error('Invalid response: missing or invalid allSeoData');
    }
    
    console.log('✅ Response structure is valid');
    console.log(`📊 Found ${data.allSeoData.length} page(s) analyzed`);
    console.log(`📊 Generated ${data.seoFeedback.length} SEO feedback entries`);
    
    // Step 3: Analyze the main page data
    console.log('\n🔍 Step 3: Analyzing Main Page Data');
    console.log('-'.repeat(40));
    
    const mainPage = data.allSeoData[0];
    const mainFeedback = data.seoFeedback[0];
    
    console.log(`URL: ${mainPage.url}`);
    console.log(`Title: ${mainPage.title}`);
    console.log(`Meta Description: ${mainPage.metaDescription || 'None'}`);
    console.log(`Keywords: ${mainPage.keywords || 'None'}`);
    console.log(`Content Length: ${mainPage.content.length} characters`);
    console.log(`Images Count: ${mainPage.images.length}`);
    console.log(`Links Count: ${mainPage.links.length}`);
    
    // Display headings structure
    console.log('\n📝 Headings Structure:');
    Object.entries(mainPage.headings).forEach(([level, headings]) => {
      console.log(`  ${level.toUpperCase()}: ${headings.length} heading(s)`);
      headings.forEach((heading, index) => {
        console.log(`    ${index + 1}. ${heading.substring(0, 80)}${heading.length > 80 ? '...' : ''}`);
      });
    });
    
    // Step 4: Analyze SEO scores
    console.log('\n📊 Step 4: SEO Score Analysis');
    console.log('-'.repeat(40));
    
    console.log(`Raw Score: ${mainFeedback.score}/${mainFeedback.totalPossibleScore} (${((mainFeedback.score / mainFeedback.totalPossibleScore) * 100).toFixed(1)}%)`);
    console.log(`Weighted Score: ${mainFeedback.weightedScore}%`);
    
    // Display detailed scores for each metric
    console.log(`\n📈 Detailed SEO Analysis:`);
    Object.entries(mainFeedback.details).forEach(([metric, detail]) => {
      const percentage = ((detail.score / detail.maxScore) * 100).toFixed(1);
      const status = detail.score === detail.maxScore ? '✅' : detail.score > detail.maxScore * 0.7 ? '⚠️' : '❌';
      
      console.log(`\n  ${status} ${metric.toUpperCase()}: ${detail.score}/${detail.maxScore} (${percentage}%)`);
      
      if (detail.positiveFeedback.length > 0) {
        console.log(`    ✅ Positive:`);
        detail.positiveFeedback.forEach(msg => console.log(`      • ${msg}`));
      }
      
      if (detail.negativeFeedback.length > 0) {
        console.log(`    ❌ Issues:`);
        detail.negativeFeedback.forEach(msg => console.log(`      • ${msg}`));
      }
    });
    
    // Step 5: Test specific improvements
    console.log('\n🧪 Step 5: Testing Recent Improvements');
    console.log('-'.repeat(40));
    
    // Test heading analysis
    const headingDetail = mainFeedback.details.headings;
    console.log(`\n📝 Heading Analysis Test:`);
    console.log(`  Score: ${headingDetail.score}/${headingDetail.maxScore}`);
    console.log(`  Has H1: ${mainPage.headings.h1 ? 'Yes' : 'No'}`);
    console.log(`  Heading Levels: ${Object.keys(mainPage.headings).join(', ')}`);
    console.log(`  Auto-keyword extraction working: ${headingDetail.positiveFeedback.some(f => f.includes('meaningful keywords')) ? 'Yes' : 'No'}`);
    
    // Test technical SEO
    const technicalDetail = mainFeedback.details.technical;
    console.log(`\n⚙️ Technical SEO Test:`);
    console.log(`  Score: ${technicalDetail.score}/${technicalDetail.maxScore}`);
    console.log(`  HTTPS: ${mainPage.url.startsWith('https://') ? 'Yes' : 'No'}`);
    console.log(`  URL Length: ${mainPage.url.length} characters`);
    
    // Test weighted scoring
    console.log(`\n⚖️ Weighted Scoring Test:`);
    console.log(`  Weighted Score: ${mainFeedback.weightedScore}%`);
    console.log(`  Raw Score: ${((mainFeedback.score / mainFeedback.totalPossibleScore) * 100).toFixed(1)}%`);
    console.log(`  Difference: ${(mainFeedback.weightedScore - ((mainFeedback.score / mainFeedback.totalPossibleScore) * 100)).toFixed(1)}%`);
    
    // Step 6: Performance and recommendations
    console.log('\n⚡ Step 6: Performance Summary');
    console.log('-'.repeat(40));
    console.log(`Total Processing Time: ${apiTime}ms`);
    console.log(`Pages Analyzed: ${data.allSeoData.length}`);
    console.log(`Overall SEO Grade: ${getGrade(mainFeedback.weightedScore)}`);
    
    // Count issues
    const allIssues = Object.values(mainFeedback.details)
      .flatMap(detail => detail.negativeFeedback)
      .filter(issue => issue.length > 0);
    
    console.log(`\n💡 Issues Found: ${allIssues.length}`);
    if (allIssues.length > 0) {
      console.log('Top issues:');
      allIssues.slice(0, 3).forEach((issue, index) => {
        console.log(`  ${index + 1}. ${issue}`);
      });
    } else {
      console.log('🎉 No major SEO issues found!');
    }
    
    // Step 7: Validation against expected results
    console.log('\n✅ Step 7: Validation Results');
    console.log('-'.repeat(40));
    
    const validations = [
      {
        name: 'Title exists',
        test: () => mainPage.title && mainPage.title.length > 0,
        expected: true
      },
      {
        name: 'H1 heading exists',
        test: () => mainPage.headings.h1 && mainPage.headings.h1.length > 0,
        expected: true
      },
      {
        name: 'HTTPS enabled',
        test: () => mainPage.url.startsWith('https://'),
        expected: true
      },
      {
        name: 'Content length adequate',
        test: () => mainPage.content.length > 100,
        expected: true
      },
      {
        name: 'Weighted scoring implemented',
        test: () => typeof mainFeedback.weightedScore === 'number',
        expected: true
      },
      {
        name: 'Technical SEO included',
        test: () => mainFeedback.details.technical !== undefined,
        expected: true
      }
    ];
    
    let passedValidations = 0;
    validations.forEach(validation => {
      const result = validation.test();
      const status = result === validation.expected ? '✅' : '❌';
      console.log(`  ${status} ${validation.name}: ${result}`);
      if (result === validation.expected) passedValidations++;
    });
    
    console.log(`\n📊 Validation Summary: ${passedValidations}/${validations.length} tests passed`);
    
    console.log('\n✅ Integration test completed successfully!');
    return {
      success: true,
      data,
      apiTime,
      overallScore: mainFeedback.weightedScore,
      validationsPassed: passedValidations,
      totalValidations: validations.length
    };
    
  } catch (error) {
    console.error('\n❌ Integration test failed:');
    console.error(error.message);
    return {
      success: false,
      error: error.message
    };
  }
}

// Helper function to get grade
function getGrade(score) {
  if (score >= 80) return 'A';
  if (score >= 70) return 'B';
  if (score >= 60) return 'C';
  if (score >= 50) return 'D';
  return 'F';
}

// Run the test
runIntegrationTest()
  .then(result => {
    if (result.success) {
      console.log(`\n🎯 Final Result: Grade ${getGrade(result.overallScore)} (${result.overallScore}%)`);
      console.log(`📈 Validations: ${result.validationsPassed}/${result.totalValidations} passed`);
      process.exit(0);
    } else {
      console.log(`\n💥 Test failed: ${result.error}`);
      process.exit(1);
    }
  })
  .catch(error => {
    console.error('Test runner error:', error);
    process.exit(1);
  });
