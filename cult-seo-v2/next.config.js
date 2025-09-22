/** @type {import('next').NextConfig} */
const nextConfig = {
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "**",
        port: "",
        pathname: "**",
      },
      {
        protocol: "http",
        hostname: "**",
        port: "",
        pathname: "**",
      },
    ],
  },
  experimental: {
    serverActions: {
      bodySizeLimit: "10mb", // Increase from default 1mb to 10mb
      allowedOrigins: ["localhost:3000", "cult-seo.vercel.app"],
    },
  },
  // Configure max duration for server actions
};

module.exports = nextConfig;
