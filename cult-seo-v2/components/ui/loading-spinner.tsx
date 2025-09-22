import { Loader2 } from "lucide-react";

export function Spinner({
  color,
  size = 30,
}: {
  color: string;
  size?: number;
}) {
  return <Loader2 size={size} className="animate-spin" style={{ color }} />;
}
