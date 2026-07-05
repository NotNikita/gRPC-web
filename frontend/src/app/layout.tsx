import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Crypto gRPC-Web Demo",
  description: "Next.js SSR + Go gRPC + Envoy gRPC-web streaming demo",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
