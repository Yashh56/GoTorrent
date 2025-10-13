import { SettingsProvider } from '@/context/settingsContext';
import './globals.css';
import type { Metadata } from 'next';
import { Inter } from 'next/font/google';
import { Toaster } from '@/components/ui/toaster';

const inter = Inter({ subsets: ['latin'] });

export const metadata: Metadata = {
  title: 'GoTorrent Dashboard',
  description: 'Modern BitTorrent client dashboard for managing downloads and uploads',
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark">
      <SettingsProvider>
        <body className={inter.className}>{children} <Toaster /></body>
      </SettingsProvider>
    </html>
  );
}