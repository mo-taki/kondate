import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "kondate",
  description: "食材管理と献立提案",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="ja">
      <body>{children}</body>
    </html>
  );
}
