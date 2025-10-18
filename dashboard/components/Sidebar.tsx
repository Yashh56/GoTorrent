"use client";

import axios from "axios";
import { Download, Plus, BarChart3, Settings, Home } from "lucide-react";
import Link from "next/link";
import { useRouter, usePathname } from "next/navigation";
import { useEffect, useState } from "react";

interface SidebarProps {
  activeView: string;
  setActiveView: (view: string) => void;
}

export default function Sidebar({ activeView, setActiveView }: SidebarProps) {
  const router = useRouter();
  const pathname = usePathname();

  const menuItems = [
    { id: "torrents", label: "Torrents", icon: Download, path: "/" },
    { id: "add", label: "Add Torrent", icon: Plus, path: "/add" },
    { id: "statistics", label: "Statistics", icon: BarChart3, path: "/statistics" },
    { id: "settings", label: "Settings", icon: Settings, path: "/settings" },
  ];

  const [active,setActive] = useState(0);
  const [downloadSpeed, setDownloadSpeed] = useState(0);

  useEffect(()=>{
    const getQuickStats = async () => {
      try {
        const res = await axios.get('http://localhost:8080/quick-stats')
        console.log(res.data);
        setActive(res.data.activeDownloads);
        setDownloadSpeed(res.data.totalDownloadSpeed);
      } catch (error) {
        console.log(error)
      }
    }
    getQuickStats();

    const interval = setInterval(getQuickStats, 5000);

    // Cleanup interval on unmount
    return () => clearInterval(interval);
  },[])

  const formatBytes = (bytes: number, decimals = 2) => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
  }

  const format = formatBytes(downloadSpeed);

  return (
    <div className="w-64 bg-gray-800 p-6 min-h-screen">
      <div className="flex items-center gap-3 mb-8">
        {/* <Home className="h-8 w-8 text-green-500" /> */}
        <span className="text-xl font-bold">GoTorrent</span>
      </div>

      <nav>
        <ul className="space-y-2">
  {menuItems.map((item) => {
    const Icon = item.icon;
    const isActive = pathname === item.path || activeView === item.id;
    return (
      <li key={item.id}>
        <Link
          href={item.path}
          onClick={() => setActiveView(item.id)}
          className={`w-full flex items-center gap-3 px-4 py-3 rounded-lg transition-colors ${
            isActive
              ? "bg-green-600 text-white"
              : "text-gray-300 hover:bg-gray-700 hover:text-white"
          }`}
        >
          <Icon className="h-5 w-5" />
          {item.label}
        </Link>
      </li>
    );
  })}
</ul>
      </nav>

      <div className="mt-8 p-4 bg-gray-700 rounded-lg">
        <h3 className="font-semibold mb-2">Quick Stats</h3>
        <div className="space-y-2 text-sm">
          <div className="flex justify-between">
            <span className="text-gray-300">Active:</span>
            <span className="text-green-400">{active} </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Download:</span>
            <span className="text-blue-400">{format}</span>
          </div>
        </div>
      </div>
    </div>
  );
}
