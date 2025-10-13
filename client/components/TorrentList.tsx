"use client";

import { useEffect, useState, useRef, memo, useMemo, useCallback } from 'react';
import {
  Play,
  Pause,
  Trash2,
  Download,
  Upload,
  Users,
  HardDrive,
  Search,
  Clock,
  FileText,
  Activity,
  Check,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Progress } from '@/components/ui/progress';
import axios from 'axios';
import { useSettings } from '@/context/settingsContext';
import { Dialog } from './Dialog';

interface Torrent {
  InfoHash: string;
  Name: string;
  TotalLength: number;
  Status: string;
  BytesDownloaded: number;
  ActivePeers: number;
  UploadSpeed: number;
  DownloadSpeed: number;
  ETA: number;
}

type TorrentList = Record<string, Torrent>;

interface ListTorrentsReply {
  Torrents: TorrentList;
}

// Memoized torrent card component to prevent unnecessary re-renders
const TorrentCard = memo(({
  torrent,
  onPause,
  onResume,
  onDelete
}: {
  torrent: Torrent;
  onPause: (hash: string) => void;
  onResume: (hash: string) => void;
  onDelete: (hash: string) => void;
}) => {
  const formatBytes = useCallback((bytes: number, decimals = 2) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
  }, []);

  const formatSpeed = useCallback((bytesPerSecond: number): string => {
    return formatBytes(bytesPerSecond) + '/s';
  }, [formatBytes]);

  const formatETA = useCallback((seconds: number): string => {
    if (seconds <= 0) return '∞';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = Math.floor(seconds % 60);
    let parts: string[] = [];
    if (h > 0) parts.push(`${h}h`);
    if (m > 0) parts.push(`${m}m`);
    if (h === 0 && s > 0) parts.push(`${s}s`);
    return parts.join(' ') || '0s';
  }, []);

  const getStatusColor = useCallback((status: string) => {
    const statusLower = status.toLowerCase();
    if (statusLower.includes('downloading')) return 'text-blue-400';
    if (statusLower.includes('seeding')) return 'text-green-400';
    if (statusLower.includes('paused')) return 'text-yellow-400';
    if (statusLower.includes('completed')) return 'text-purple-400';
    if (statusLower.includes('error')) return 'text-red-400';
    return 'text-gray-400';
  }, []);

  const getStatusIcon = useCallback((status: string) => {
    const statusLower = status.toLowerCase();
    if (statusLower.includes('downloading')) return <Download className="h-4 w-4" />;
    if (statusLower.includes('seeding')) return <Upload className="h-4 w-4" />;
    if (statusLower.includes('paused')) return <Pause className="h-4 w-4" />;
    if (statusLower.includes('completed')) return <FileText className="h-4 w-4" />;
    return <Activity className="h-4 w-4" />;
  }, []);

  const progress = useMemo(() =>
    torrent.TotalLength > 0 ? (torrent.BytesDownloaded / torrent.TotalLength) * 100 : 0,
    [torrent.BytesDownloaded, torrent.TotalLength]
  );

  const statusLower = torrent.Status.toLowerCase();

  return (
    <div className="group bg-gradient-to-br from-gray-800/40 to-gray-900/40 backdrop-blur-sm rounded-2xl p-6 border border-gray-700/50 hover:border-gray-600/50 transition-all duration-300 hover:shadow-2xl hover:shadow-blue-500/10">
      <div className="flex items-start justify-between mb-6">
        <div className="flex-1 min-w-0">
          <h3 className="font-semibold text-xl mb-2 truncate text-gray-100 group-hover:text-white transition-colors" title={torrent.Name}>
            {torrent.Name}
          </h3>
          <div className="flex items-center gap-4 text-sm">
            <span className={`flex items-center gap-2 px-3 py-1 rounded-full bg-gray-800/50 ${getStatusColor(torrent.Status)}`}>
              {getStatusIcon(torrent.Status)}
              {torrent.Status}
            </span>
            <span className="text-gray-400">{formatBytes(torrent.TotalLength)}</span>
          </div>
        </div>
        {statusLower === 'downloading' && (
          <div className="flex gap-2">
            <Dialog
              description={`Are you sure you want to pause "${torrent.Name}"?`}
              icon={<Pause className="h-4 w-4" />}
              triggerAction={() => onPause(torrent.InfoHash)}
              triggerText='Pause'
              cancelText='Cancel'
              triggerVariant='outline'
              actionText='Pause'
            />
             <Dialog
              description={`Are you sure you want to delete "${torrent.Name}"? This action cannot be undone.`}
              icon={<Trash2 className="h-4 w-4" />}
              triggerAction={() => onDelete(torrent.InfoHash)}
              triggerText='Delete'
              cancelText='Cancel'
              triggerVariant='destructive'
              actionText='Delete'
            />
          </div>
        )}
        {statusLower === "paused" && (
          <div className="flex gap-2">
            <Button
              size="sm"
              variant="outline"
              onClick={() => onResume(torrent.InfoHash)}
              className="border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white hover:border-gray-500 transition-all"
            >
              <Play className="h-4 w-4" />
            </Button>
            <Dialog
              description={`Are you sure you want to delete "${torrent.Name}"? This action cannot be undone.`}
              icon={<Trash2 className="h-4 w-4" />}
              triggerAction={() => onDelete(torrent.InfoHash)}
              triggerText='Delete'
              cancelText='Cancel'
              triggerVariant='destructive'
              actionText='Delete'
            />
          </div>
        )}
        {statusLower === "stopped" && (
          <div className="flex gap-2">
            <Dialog
              description={`Are you sure you want to delete "${torrent.Name}"? This action cannot be undone.`}
              icon={<Trash2 className="h-4 w-4" />}
              triggerAction={() => onDelete(torrent.InfoHash)}
              triggerText='Delete'
              cancelText='Cancel'
              triggerVariant='destructive'
              actionText='Delete'
            />
          </div>
        )}
        {statusLower === "completed" && (
          <div className="flex gap-2">
            <Button size="sm" variant="outline">
              <Check className="h-4 w-4 text-green-400" />
            </Button>
            <Dialog
              description={`Are you sure you want to delete "${torrent.Name}"? This action cannot be undone.`}
              icon={<Trash2 className="h-4 w-4" />}
              triggerAction={() => onDelete(torrent.InfoHash)}
              triggerText='Delete'
              cancelText='Cancel'
              triggerVariant='destructive'
              actionText='Delete'
            />
          </div>
        )}
      </div>

      <div className="mb-6">
        <div className="flex justify-between items-center text-sm mb-3">
          <span className="text-gray-300">
            {formatBytes(torrent.BytesDownloaded)} / {formatBytes(torrent.TotalLength)}
          </span>
          <span className="font-semibold text-white">{progress.toFixed(1)}%</span>
        </div>
        <div className="relative">
          <Progress value={progress} className="h-3 bg-gray-800 rounded-full overflow-hidden" />
          <div className="absolute inset-0 bg-gradient-to-r from-blue-500/20 to-cyan-500/20 rounded-full opacity-50"></div>
        </div>
      </div>

      <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
        <div className="bg-gray-800/30 rounded-xl p-4 border border-gray-700/50">
          <div className="flex items-center gap-2 mb-1">
            <Download className="h-4 w-4 text-blue-400" />
            <span className="text-xs text-gray-400 uppercase tracking-wide">Download</span>
          </div>
          <p className="font-semibold text-white">{formatSpeed(torrent.DownloadSpeed)}</p>
        </div>
        <div className="bg-gray-800/30 rounded-xl p-4 border border-gray-700/50">
          <div className="flex items-center gap-2 mb-1">
            <Users className="h-4 w-4 text-purple-400" />
            <span className="text-xs text-gray-400 uppercase tracking-wide">Peers</span>
          </div>
          <p className="font-semibold text-white">{torrent.ActivePeers}</p>
        </div>
        <div className="bg-gray-800/30 rounded-xl p-4 border border-gray-700/50">
          <div className="flex items-center gap-2 mb-1">
            <Clock className="h-4 w-4 text-orange-400" />
            <span className="text-xs text-gray-400 uppercase tracking-wide">ETA</span>
          </div>
          <p className="font-semibold text-white">
            {progress >= 100 ? 'Complete' : formatETA(torrent.ETA)}
          </p>
        </div>
      </div>
    </div>
  );
}, (prevProps, nextProps) => {
  // Custom comparison for memo - only re-render if these specific fields change
  const prev = prevProps.torrent;
  const next = nextProps.torrent;

  return (
    prev.BytesDownloaded === next.BytesDownloaded &&
    prev.DownloadSpeed === next.DownloadSpeed &&
    prev.UploadSpeed === next.UploadSpeed &&
    prev.ActivePeers === next.ActivePeers &&
    prev.Status === next.Status &&
    prev.ETA === next.ETA
  );
});

TorrentCard.displayName = 'TorrentCard';

export default function TorrentList() {
  const [torrents, setTorrents] = useState<TorrentList>({});
  const [searchTerm, setSearchTerm] = useState('');
  const [filter, setFilter] = useState('all');

  console.log(torrents)

  const settings = useSettings();
  const notificationsEnabled = settings?.notificationsEnabled ?? true;
  const notifiedTorrents = useRef<Set<string>>(new Set());
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout>();

  const sendCompletionNotification = useCallback((torrent: Torrent) => {
    if (!notificationsEnabled) return;
    if (!('Notification' in window) || Notification.permission !== 'granted') return;
    if (notifiedTorrents.current.has(torrent.InfoHash)) return;

    const progress = torrent.TotalLength > 0
      ? (torrent.BytesDownloaded / torrent.TotalLength) * 100
      : 0;

    if (progress >= 100 || torrent.Status.toLowerCase() === 'completed' || torrent.Status.toLowerCase() === 'seeding') {
      notifiedTorrents.current.add(torrent.InfoHash);

      const formatBytes = (bytes: number) => {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
      };

      const notification = new Notification('Torrent Download Complete! 🎉', {
        body: `${torrent.Name}\nSize: ${formatBytes(torrent.TotalLength)}`,
        icon: '✅',
        badge: '📥',
        tag: torrent.InfoHash,
        requireInteraction: false,
        silent: false
      });

      setTimeout(() => notification.close(), 10000);

      if ('vibrate' in navigator) {
        navigator.vibrate([200, 100, 200]);
      }
    }
  }, [notificationsEnabled]);

  // Throttle WebSocket updates to reduce re-render frequency
  const lastUpdateTime = useRef<number>(0);
  const pendingUpdate = useRef<TorrentList | null>(null);
  const updateTimeoutRef = useRef<NodeJS.Timeout>();

  const processTorrentUpdate = useCallback((newTorrents: TorrentList) => {
    const now = Date.now();
    const timeSinceLastUpdate = now - lastUpdateTime.current;

    // Update immediately if it's been more than 500ms, otherwise throttle
    if (timeSinceLastUpdate >= 500) {
      lastUpdateTime.current = now;

      Object.values(newTorrents).forEach(torrent => {
        sendCompletionNotification(torrent);
      });

      setTorrents(newTorrents);
      pendingUpdate.current = null;
    } else {
      // Store the update and schedule it
      pendingUpdate.current = newTorrents;

      if (updateTimeoutRef.current) {
        clearTimeout(updateTimeoutRef.current);
      }

      updateTimeoutRef.current = setTimeout(() => {
        if (pendingUpdate.current) {
          lastUpdateTime.current = Date.now();

          Object.values(pendingUpdate.current).forEach(torrent => {
            sendCompletionNotification(torrent);
          });

          setTorrents(pendingUpdate.current);
          pendingUpdate.current = null;
        }
      }, 500 - timeSinceLastUpdate);
    }
  }, [sendCompletionNotification]);

  useEffect(() => {
    const fetchInitialTorrents = async () => {
      try {
        const res = await axios.get<ListTorrentsReply>('http://localhost:8080/torrents');
        const initialTorrents = res.data.Torrents || {};
        Object.values(initialTorrents).forEach(torrent => {
          const progress = torrent.TotalLength > 0 ? (torrent.BytesDownloaded / torrent.TotalLength) * 100 : 0;
          if (progress >= 100 || torrent.Status.toLowerCase() === 'completed' || torrent.Status.toLowerCase() === 'seeding') {
            notifiedTorrents.current.add(torrent.InfoHash);
          }
        });

        setTorrents(initialTorrents);
        console.log('Initial torrents fetched:', initialTorrents);
      } catch (error) {
        console.error('Error fetching initial torrents:', error);
      }
    };

    fetchInitialTorrents();

    const connectWebSocket = () => {
      const ws = new WebSocket('ws://localhost:8080/ws');
      wsRef.current = ws;

      ws.onopen = () => console.log('WebSocket connection established');

      ws.onmessage = (event) => {
        if (ws.readyState !== WebSocket.OPEN) return; // <- Add this
        const data: ListTorrentsReply = JSON.parse(event.data);
        if (data.Torrents) {
          processTorrentUpdate(data.Torrents);
        }
      };

      ws.onerror = (error) => {
        console.error('WebSocket error:', error);
      };

      ws.onclose = (event) => {
        console.log('WebSocket connection closed', event);
        // Only reconnect if it wasn’t intentional (e.g., component unmount)
        if (!event.wasClean) {
          reconnectTimeoutRef.current = setTimeout(connectWebSocket, 3000);
        }
      };

    };

    connectWebSocket();

    return () => {
      if (wsRef.current) {
        wsRef.current.close();
      }
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (updateTimeoutRef.current) {
        clearTimeout(updateTimeoutRef.current);
      }
    };
  }, [processTorrentUpdate]);

  // Memoize filtered torrents to avoid recalculating on every render
  const filteredTorrents = useMemo(() => {
    return Object.values(torrents)
      .filter(torrent => {
        const matchesSearch = torrent.Name.toLowerCase().includes(searchTerm.toLowerCase());
        const normalizedStatus = torrent.Status.toLowerCase();
        const matchesFilter = filter === 'all' || normalizedStatus.includes(filter);
        return matchesSearch && matchesFilter;
      })
      .sort((a, b) => {
        const aIsDownloading = a.Status.toLowerCase().includes('downloading');
        const bIsDownloading = b.Status.toLowerCase().includes('downloading');

        // Downloading torrents come first
        if (aIsDownloading && !bIsDownloading) return -1;
        if (!aIsDownloading && bIsDownloading) return 1;

        // Within same category, sort alphabetically by name
        return a.Name.localeCompare(b.Name, undefined, { sensitivity: 'base' });
      });
  }, [torrents, searchTerm, filter]);

  const handlePause = useCallback(async (infoHash: string) => {
    try {
      console.log('clicked')
      const res = await axios.post(`http://localhost:8080/torrents/${infoHash}/pause`);
      console.log(res.data);
    } catch (error) {
      console.log(error);
    }
  }, []);

  const handleResume = useCallback(async (infoHash: string) => {
    try {
      const res = await axios.post(`http://localhost:8080/torrents/${infoHash}/resume`);
      console.log(res.data)
    } catch (error) {
      console.log(error);
    }
  }, []);

  const handleDelete = useCallback(async (infoHash: string) => {
    try {
      console.log('delete clicked')
      const res = await axios.delete(`http://localhost:8080/torrents/${infoHash}`);
      console.log(res.data);
      notifiedTorrents.current.delete(infoHash);
      setTorrents((prev) => {
        const updated = { ...prev };
        delete updated[infoHash];

        // Remove deleted torrent from pending updates
        if (pendingUpdate.current) {
          delete pendingUpdate.current[infoHash];
        }

        return updated;
      });

    } catch (error) {
      console.log(error);
    }
  }, []);

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900 p-6">
      <div className="max-w-7xl mx-auto space-y-8">
        {/* Search and Filter Bar */}
        <div className="bg-gray-800/30 backdrop-blur-sm rounded-2xl p-6 border border-gray-700/50">
          <div className="flex flex-col sm:flex-row gap-4">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 h-4 w-4 text-gray-400" />
              <Input
                placeholder="Search torrents..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="pl-10 bg-gray-800/50 border-gray-600 focus:border-blue-400 focus:ring-blue-400/20 text-gray-100 placeholder-gray-400"
              />
            </div>
            <div className="flex gap-2">
              <Button
                variant={filter === 'all' ? 'default' : 'outline'}
                onClick={() => setFilter('all')}
                size="sm"
                className={filter === 'all'
                  ? 'bg-blue-600 hover:bg-blue-700 text-white'
                  : 'border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white'
                }
              >
                All
              </Button>
              <Button
                variant={filter === 'downloading' ? 'default' : 'outline'}
                onClick={() => setFilter('downloading')}
                size="sm"
                className={filter === 'downloading'
                  ? 'bg-blue-600 hover:bg-blue-700 text-white'
                  : 'border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white'
                }
              >
                Downloading
              </Button>
              <Button
                variant={filter === 'completed' ? 'default' : 'outline'}
                onClick={() => setFilter('completed')}
                size="sm"
                className={filter === 'completed'
                  ? 'bg-blue-600 hover:bg-blue-700 text-white'
                  : 'border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white'
                }
              >
                Completed
              </Button>
              <Button
                variant={filter === 'paused' ? 'default' : 'outline'}
                onClick={() => setFilter('paused')}
                size="sm"
                className={filter === 'paused'
                  ? 'bg-blue-600 hover:bg-blue-700 text-white'
                  : 'border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white'
                }
              >
                Paused
              </Button>
            </div>
          </div>
        </div>

        {/* Torrent Grid */}
        <div className="grid gap-6">
          {filteredTorrents.map((torrent) => (
            <TorrentCard
              key={torrent.InfoHash}
              torrent={torrent}
              onPause={handlePause}
              onResume={handleResume}
              onDelete={handleDelete}
            />
          ))}
        </div>

        {filteredTorrents.length === 0 && (
          <div className="text-center py-16">
            <div className="bg-gray-800/30 backdrop-blur-sm rounded-2xl p-12 border border-gray-700/50 max-w-md mx-auto">
              <HardDrive className="h-16 w-16 text-gray-600 mx-auto mb-6" />
              <h3 className="text-xl font-semibold text-gray-300 mb-2">No torrents found</h3>
              <p className="text-gray-400 mb-6">
                {searchTerm || filter !== 'all'
                  ? 'Try adjusting your search or filter criteria'
                  : 'Add your first torrent to get started'}
              </p>
              <Button className="bg-blue-600 hover:bg-blue-700 text-white">
                Add Torrent
              </Button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}