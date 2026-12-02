import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Twin Gates Medical Services",
  description: "Clinic operations, appointments and patient management.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
