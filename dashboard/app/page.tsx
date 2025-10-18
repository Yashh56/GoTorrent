"use client";

import { useState } from 'react';
import TorrentList from '@/components/TorrentList';
import AddTorrent from '@/components/AddTorrent';
import Statistics from '@/components/Statistics';
import Sidebar from '@/components/Sidebar';
import Settings from '@/components/Settings';

export default function Dashboard() {
  const [activeView, setActiveView] = useState('torrents');

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <div className="flex">
        <Sidebar activeView={activeView} setActiveView={setActiveView} />
        <main className="flex-1 p-6">
          <div className="mb-8">
            <h1 className="text-3xl font-bold mb-2">GoTorrent Dashboard</h1>
            <p className="text-gray-400"></p>
          </div>
          
         <TorrentList />
        </main>
      </div>
    </div>
  );
}