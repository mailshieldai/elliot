"use client";
import Image from "next/image";
import { useEffect, useState } from "react";
import placeholderImg from "@/assets/placeholder.png";

export const ImageWithFallback = ({
  fallback = placeholderImg,
  alt,
  src,
  ...props
}) => {
  const [error, setError] = useState(null);

  useEffect(() => {
    setError(null);
  }, [src]);

  return (
    <Image
      alt={alt}
      onError={setError}
      src={error ? placeholderImg : src}
      {...props}
    />
  );
};
