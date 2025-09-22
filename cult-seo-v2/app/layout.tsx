import { Metadata, Viewport } from "next";
import { Inter } from "next/font/google";
import "./globals.css";

import { cn } from "@/lib/utils";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";

import Header from "@/components/nav";

const inter = Inter({ subsets: ["latin"] });

export const metadata: Metadata = {
  title: "CleanMySEO - Enhance Your Website's SEO Quickly and Efficiently",
  description:
    "Boost your website's search engine ranking effortlessly with CleanMySEO. Our comprehensive SEO cleaning tools provide optimal website optimization for better visibility.",
  keywords: [
    "SEO",
    "website optimization",
    "SEO tools",
    "clean SEO",
    "search engine ranking",
    "website visibility",
    "SEO cleaning tools",
    "website SEO enhancement",
  ],
  authors: [
    {
      name: "Jordan Gilliam",
      url: "https://www.newcult.co",
    },
  ],
  openGraph: {
    title: "CleanMySEO - Optimize Your Website's SEO",
    description:
      "CleanMySEO offers tools to enhance your website's SEO, improve search engine rankings, and increase online visibility.",
    url: "https://cleanmyseo.com",
    type: "website",
    images: [
      {
        url: "https://cleanmyseo.com/og.png",
      },
    ],
  },
};

export const viewport: Viewport = {
  initialScale: 1,
  width: "device-width",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body
        className={cn(inter.className, "bg-black/95 flex flex-col h-screen ")}
      >
        <TooltipProvider>
          <Header>{children}</Header>
        </TooltipProvider>
        <Toaster richColors />
      </body>
    </html>
  );
}
