"use client";

import { Download, Plus, BarChart3, Settings, Home } from "lucide-react";
import { useRouter, usePathname } from "next/navigation";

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
                <button
                  onClick={() => {
                    setActiveView(item.id);
                    router.push(item.path); // navigate to route
                  }}
                  className={`w-full flex items-center gap-3 px-4 py-3 rounded-lg transition-colors ${
                    isActive
                      ? "bg-green-600 text-white"
                      : "text-gray-300 hover:bg-gray-700 hover:text-white"
                  }`}
                >
                  <Icon className="h-5 w-5" />
                  {item.label}
                </button>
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
            <span className="text-green-400">12</span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Download:</span>
            <span className="text-blue-400">2.5 MB/s</span>
          </div>
        </div>
      </div>
    </div>
  );
}
