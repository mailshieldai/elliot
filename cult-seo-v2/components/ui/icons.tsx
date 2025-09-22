import {
  Zap,
  Info,
  Hash,
  Globe,
  ImageIcon,
  FileText,
  Target,
  Link,
  Code,
  Share2,
  Twitter,
  HelpCircle,
  BookOpen,
  AlertCircle,
  Settings,
  Lightbulb,
  Layout,
} from "lucide-react";

export const getIcon = (key: string) => {
  switch (key) {
    case "title":
      return <Globe className=" text-blue-light fill-blue-light/20 stroke-1" />;
    case "metaDescription":
      return (
        <Zap className=" text-yellow-light fill-yellow-light/20 stroke-1" />
      );
    case "images":
    case "image":
      return (
        <ImageIcon className=" text-purple-light fill-purple-light/20 stroke-1" />
      );
    case "headings":
      return <Hash className=" text-cyan-light fill-cyan-light/20 stroke-1" />;
    case "keywords":
      return (
        <Info className=" text-orange-light fill-orange-light/20 stroke-1" />
      );
    case "content":
      return (
        <FileText className=" text-green-light fill-green-light/20 stroke-1" />
      );
    case "cta":
      return <Target className=" text-red-light fill-red-light/20 stroke-1" />;
    case "url":
      return (
        <Link className=" text-indigo-light fill-indigo-light/20 stroke-1" />
      );
    case "link":
      return (
        <Link className=" text-indigo-light fill-indigo-light/20 stroke-1" />
      );
    case "schema":
      return <Code className=" text-pink-light fill-pink-light/20 stroke-1" />;
    case "social":
      return (
        <Share2 className=" text-blue-light fill-blue-light/20 stroke-1" />
      );
    case "twitter":
      return (
        <Twitter className=" text-blue-light fill-blue-light/20 stroke-1" />
      );
    case "faq":
      return (
        <HelpCircle className=" text-yellow-light fill-yellow-light/20 stroke-1" />
      );
    case "topics":
      return (
        <BookOpen className=" text-green-light fill-green-light/20 stroke-1" />
      );
    case "gaps":
      return (
        <AlertCircle className=" text-red-light fill-red-light/20 stroke-1" />
      );
    case "technical":
      return (
        <Settings className=" text-gray-light fill-gray-light/20 stroke-1" />
      );
    case "suggestions":
      return (
        <Lightbulb className=" text-yellow-light fill-yellow-light/20 stroke-1" />
      );
    case "structure":
      return (
        <Layout className=" text-purple-light fill-purple-light/20 stroke-1" />
      );
    default:
      return <Info className="" />;
  }
};
