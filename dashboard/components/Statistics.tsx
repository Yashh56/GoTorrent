"use client";

import { useEffect, useState, useRef, memo, useMemo, useCallback } from 'react';
import { TrendingUp, TrendingDown, HardDrive, Users, Clock, Wifi } from 'lucide-react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

interface SpeedData {
  ActivePeers: number;
  TotalDownloadSpeed: number;
  UploadSpeed: number;
  TotalDownloaded: number;
  TotalUploaded: number;
}

// Helper function to format bytes
const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

// Helper function to format speed
const formatSpeed = (bytesPerSecond: number): string => {
  return formatBytes(bytesPerSecond) + '/s';
};

// Memoized stat card component
const StatCard = memo(({ 
  title, 
  value, 
  description, 
  icon: Icon, 
  iconColor 
}: { 
  title: string;
  value: string;
  description: string;
  icon: any;
  iconColor: string;
}) => (
  <Card className="bg-gray-800 border-gray-700">
    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
      <CardTitle className="text-sm font-medium text-gray-300">
        {title}
      </CardTitle>
      <Icon className={`h-4 w-4 ${iconColor}`} />
    </CardHeader>
    <CardContent>
      <div className="text-2xl font-bold text-white">
        {value}
      </div>
      <p className="text-xs text-gray-400">
        {description}
      </p>
    </CardContent>
  </Card>
));

StatCard.displayName = 'StatCard';

// Memoized connection status component
const ConnectionStatus = memo(({ connected, status }: { connected: boolean; status: { text: string; color: string } }) => (
  <div className="flex items-center gap-2">
    <div className={`w-2 h-2 rounded-full ${connected ? 'bg-green-400' : 'bg-red-400'}`}></div>
    <span className={`text-sm ${status.color}`}>
      {status.text}
    </span>
  </div>
));

ConnectionStatus.displayName = 'ConnectionStatus';

// Memoized chart component
const BandwidthChart = memo(({ 
  speedHistory, 
  downloadSpeed, 
  uploadSpeed 
}: { 
  speedHistory: Array<{ time: string; speed: number }>;
  downloadSpeed: string;
  uploadSpeed: string;
}) => (
  <Card className="bg-gray-800 border-gray-700">
    <CardHeader>
      <CardTitle className="flex items-center gap-2 text-white">
        <Wifi className="h-5 w-5 text-green-400" />
        Live Bandwidth Usage
      </CardTitle>
    </CardHeader>
    <CardContent>
      <div className="h-64">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart data={speedHistory}>
            <CartesianGrid strokeDasharray="3 3" stroke="#374151" />
            <XAxis 
              dataKey="time" 
              stroke="#9CA3AF"
              tick={{ fontSize: 12 }}
              interval="preserveStartEnd"
            />
            <YAxis 
              stroke="#9CA3AF"
              tick={{ fontSize: 12 }}
              label={{ value: 'MB/s', angle: -90, position: 'insideLeft', style: { fill: '#9CA3AF' } }}
            />
            <Tooltip 
              contentStyle={{ 
                backgroundColor: '#1F2937', 
                border: '1px solid #374151',
                borderRadius: '6px',
                color: '#fff'
              }}
              formatter={(value: number) => [`${value.toFixed(2)} MB/s`, 'Download Speed']}
            />
            <Line 
              type="monotone" 
              dataKey="speed" 
              stroke="#10B981" 
              strokeWidth={2}
              dot={false}
              isAnimationActive={false}
            />
          </LineChart>
        </ResponsiveContainer>
      </div>
      <div className="mt-4 grid grid-cols-2 gap-4">
        <div className="text-center">
          <div className="text-lg font-semibold text-green-400">
            ↓ {downloadSpeed}
          </div>
          <div className="text-sm text-gray-400">Live Download</div>
        </div>
        <div className="text-center">
          <div className="text-lg font-semibold text-blue-400">
            ↑ {uploadSpeed}
          </div>
          <div className="text-sm text-gray-400">Live Upload</div>
        </div>
      </div>
    </CardContent>
  </Card>
), (prev, next) => {
  // Only re-render if speeds change significantly or history length changes
  return prev.downloadSpeed === next.downloadSpeed &&
         prev.uploadSpeed === next.uploadSpeed &&
         prev.speedHistory.length === next.speedHistory.length;
});

BandwidthChart.displayName = 'BandwidthChart';

// Memoized session statistics component
const SessionStats = memo(({ 
  data,
  connectionStatus,
  lastUpdate
}: {
  data: SpeedData | null;
  connectionStatus: { text: string; color: string };
  lastUpdate: Date | null;
}) => {
  const shareRatio = useMemo(() => {
    if (!data || data.TotalDownloaded === 0) return '0.00';
    return (data.TotalUploaded / data.TotalDownloaded).toFixed(2);
  }, [data?.TotalDownloaded, data?.TotalUploaded]);

  return (
    <Card className="bg-gray-800 border-gray-700">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-white">
          <Clock className="h-5 w-5 text-purple-400" />
          Session Statistics
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          <div className="flex justify-between">
            <span className="text-gray-300">Total Downloaded:</span>
            <span className="text-green-400 font-medium">
              {data ? formatBytes(data.TotalDownloaded) : '0 B'}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Total Uploaded:</span>
            <span className="text-blue-400 font-medium">
              {data?.TotalUploaded ? formatBytes(data.TotalUploaded) : '0 B'}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Share Ratio:</span>
            <span className="text-orange-400 font-medium">
              {shareRatio}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Active Peers:</span>
            <span className="text-white font-medium">
              {data ? data.ActivePeers : 0}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Connection:</span>
            <span className={`font-medium ${connectionStatus.color}`}>
              {connectionStatus.text}
            </span>
          </div>
          <div className="flex justify-between">
            <span className="text-gray-300">Last Update:</span>
            <span className="text-white font-medium">
              {lastUpdate ? lastUpdate.toLocaleTimeString() : 'Never'}
            </span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}, (prev, next) => {
  return prev.data?.TotalDownloaded === next.data?.TotalDownloaded &&
         prev.data?.TotalUploaded === next.data?.TotalUploaded &&
         prev.data?.ActivePeers === next.data?.ActivePeers &&
         prev.connectionStatus.text === next.connectionStatus.text &&
         prev.lastUpdate?.getTime() === next.lastUpdate?.getTime();
});

SessionStats.displayName = 'SessionStats';

// Memoized network info component
const NetworkInfo = memo(({ 
  data,
  connectionStatus,
  lastUpdate
}: {
  data: SpeedData | null;
  connectionStatus: { text: string; color: string };
  lastUpdate: Date | null;
}) => {
  const ratio = useMemo(() => {
    if (!data || data.TotalDownloaded === 0) return '0.00';
    return ((data.TotalUploaded || 0) / data.TotalDownloaded).toFixed(2);
  }, [data?.TotalDownloaded, data?.TotalUploaded]);

  return (
    <Card className="bg-gray-800 border-gray-700">
      <CardHeader>
        <CardTitle className="text-white">Live Network Information</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <div>
            <h4 className="font-medium text-gray-300 mb-3">Current Session</h4>
            <div className="space-y-2">
              <div className="flex justify-between">
                <span className="text-gray-400">Downloaded:</span>
                <span className="text-green-400 font-medium">
                  {data ? formatBytes(data.TotalDownloaded) : '0 B'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Uploaded:</span>
                <span className="text-blue-400 font-medium">
                  {data?.TotalUploaded ? formatBytes(data.TotalUploaded) : '0 B'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Peers:</span>
                <span className="text-white font-medium">
                  {data ? data.ActivePeers : 0}
                </span>
              </div>
            </div>
          </div>
          
          <div>
            <h4 className="font-medium text-gray-300 mb-3">Live Transfer Rates</h4>
            <div className="space-y-2">
              <div className="flex justify-between">
                <span className="text-gray-400">Download Speed:</span>
                <span className="text-green-400 font-medium">
                  {data ? formatSpeed(data.TotalDownloadSpeed) : '0 B/s'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Upload Speed:</span>
                <span className="text-blue-400 font-medium">
                  {data?.UploadSpeed ? formatSpeed(data.UploadSpeed) : '0 B/s'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Ratio:</span>
                <span className="text-purple-400 font-medium">
                  {ratio}
                </span>
              </div>
            </div>
          </div>
          
          <div>
            <h4 className="font-medium text-gray-300 mb-3">Connection Status</h4>
            <div className="space-y-2">
              <div className="flex justify-between">
                <span className="text-gray-400">WebSocket:</span>
                <span className={`font-medium ${connectionStatus.color}`}>
                  {connectionStatus.text}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Last Update:</span>
                <span className="text-white font-medium">
                  {lastUpdate ? 'Live' : 'Waiting...'}
                </span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-400">Update Method:</span>
                <span className="text-purple-400 font-medium">WebSocket</span>
              </div>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}, (prev, next) => {
  return prev.data?.TotalDownloaded === next.data?.TotalDownloaded &&
         prev.data?.TotalUploaded === next.data?.TotalUploaded &&
         prev.data?.TotalDownloadSpeed === next.data?.TotalDownloadSpeed &&
         prev.data?.UploadSpeed === next.data?.UploadSpeed &&
         prev.data?.ActivePeers === next.data?.ActivePeers &&
         prev.connectionStatus.text === next.connectionStatus.text &&
         prev.lastUpdate?.getTime() === next.lastUpdate?.getTime();
});

NetworkInfo.displayName = 'NetworkInfo';

export default function Statistics() {
  const [data, setData] = useState<SpeedData | null>(null);
  const [connected, setConnected] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [lastUpdate, setLastUpdate] = useState<Date | null>(null);
  const [speedHistory, setSpeedHistory] = useState<Array<{ time: string; speed: number }>>([]);
  const maxDataPoints = 60;
  
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;
  
  // Throttle updates to prevent excessive re-renders
  const lastUpdateTime = useRef<number>(0);
  const pendingUpdate = useRef<SpeedData | null>(null);
  const updateTimeoutRef = useRef<NodeJS.Timeout>();

  const processDataUpdate = useCallback((newData: SpeedData) => {
    const now = Date.now();
    const timeSinceLastUpdate = now - lastUpdateTime.current;
    
    // Update immediately if it's been more than 500ms, otherwise throttle
    if (timeSinceLastUpdate >= 500) {
      lastUpdateTime.current = now;
      
      setData(newData);
      setLastUpdate(new Date());
      setError(null);
      
      // Add to speed history
      const timeStr = new Date().toLocaleTimeString('en-US', { 
        hour12: false, 
        hour: '2-digit', 
        minute: '2-digit', 
        second: '2-digit' 
      });
      
      setSpeedHistory(prev => {
        const updated = [...prev, { 
          time: timeStr, 
          speed: newData.TotalDownloadSpeed / 1024 / 1024
        }];
        return updated.slice(-maxDataPoints);
      });
      
      pendingUpdate.current = null;
    } else {
      pendingUpdate.current = newData;
      
      if (updateTimeoutRef.current) {
        clearTimeout(updateTimeoutRef.current);
      }
      
      updateTimeoutRef.current = setTimeout(() => {
        if (pendingUpdate.current) {
          lastUpdateTime.current = Date.now();
          
          setData(pendingUpdate.current);
          setLastUpdate(new Date());
          setError(null);
          
          const timeStr = new Date().toLocaleTimeString('en-US', { 
            hour12: false, 
            hour: '2-digit', 
            minute: '2-digit', 
            second: '2-digit' 
          });
          
          setSpeedHistory(prev => {
            const updated = [...prev, { 
              time: timeStr, 
speed: pendingUpdate.current?.TotalDownloadSpeed
  ? pendingUpdate.current.TotalDownloadSpeed / 1024 / 1024
  : 0
            }];
            return updated.slice(-maxDataPoints);
          });
          
          pendingUpdate.current = null;
        }
      }, 500 - timeSinceLastUpdate);
    }
  }, []);

  const connectWebSocket = useCallback(() => {
    try {
      wsRef.current = new WebSocket('ws://localhost:8080/ws/stats');
      
      wsRef.current.onopen = () => {
        console.log('WebSocket connected');
        setConnected(true);
        setError(null);
        reconnectAttempts.current = 0;
      };

      wsRef.current.onmessage = (event) => {
        try {
          const newData: SpeedData = JSON.parse(event.data);
          processDataUpdate(newData);
        } catch (err) {
          console.error('Error parsing WebSocket data:', err);
          setError('Invalid data received');
        }
      };

      wsRef.current.onclose = (event) => {
        console.log('WebSocket disconnected:', event.code, event.reason);
        setConnected(false);
        
        if (reconnectAttempts.current < maxReconnectAttempts) {
          const delay = Math.pow(2, reconnectAttempts.current) * 1000;
          console.log(`Attempting to reconnect in ${delay}ms... (attempt ${reconnectAttempts.current + 1}/${maxReconnectAttempts})`);
          
          reconnectTimeoutRef.current = setTimeout(() => {
            reconnectAttempts.current++;
            connectWebSocket();
          }, delay);
        } else {
          setError('Connection lost. Maximum reconnection attempts reached.');
        }
      };

      wsRef.current.onerror = (error) => {
        console.error('WebSocket error:', error);
        setError('Connection error occurred');
        setConnected(false);
      };

    } catch (err) {
      console.error('Failed to create WebSocket:', err);
      setError('Failed to establish connection');
      setConnected(false);
    }
  }, [processDataUpdate]);

  const disconnect = useCallback(() => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }
    
    if (wsRef.current) {
      wsRef.current.close(1000, 'User disconnected');
      wsRef.current = null;
    }
    
    setConnected(false);
    reconnectAttempts.current = 0;
  }, []);

  const manualReconnect = useCallback(() => {
    disconnect();
    reconnectAttempts.current = 0;
    setError(null);
    connectWebSocket();
  }, [disconnect, connectWebSocket]);

  useEffect(() => {
    connectWebSocket();

    return () => {
      disconnect();
      if (updateTimeoutRef.current) {
        clearTimeout(updateTimeoutRef.current);
      }
    };
  }, [connectWebSocket, disconnect]);

  const connectionStatus = useMemo(() => {
    if (connected) return { text: 'Connected', color: 'text-green-400' };
    if (error) return { text: 'Error', color: 'text-red-400' };
    return { text: 'Connecting...', color: 'text-yellow-400' };
  }, [connected, error]);

  // Memoize formatted values
  const downloadSpeedStr = useMemo(() => 
    data ? formatSpeed(data.TotalDownloadSpeed) : '0 B/s',
    [data?.TotalDownloadSpeed]
  );

  const uploadSpeedStr = useMemo(() => 
    data?.UploadSpeed ? formatSpeed(data.UploadSpeed) : '0 B/s',
    [data?.UploadSpeed]
  );

  const totalDownloadedStr = useMemo(() => 
    data ? formatBytes(data.TotalDownloaded) : '0 B',
    [data?.TotalDownloaded]
  );

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <div className="flex items-center gap-4">
          <h2 className="text-2xl font-bold">Statistics Overview</h2>
          <ConnectionStatus connected={connected} status={connectionStatus} />
        </div>
        <div className="flex gap-2">
          {!connected && (
            <Button
              onClick={manualReconnect}
              className="bg-blue-600 hover:bg-blue-700"
            >
              Reconnect
            </Button>
          )}
        </div>
      </div>

      {error && (
        <Card className="bg-red-900/20 border-red-500">
          <CardContent className="p-4">
            <div className="flex justify-between items-center">
              <span className="text-red-400">{error}</span>
              <Button
                onClick={manualReconnect}
                size="sm"
                className="bg-red-600 hover:bg-red-700"
              >
                Retry
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Download Speed"
          value={downloadSpeedStr}
          description="Live download rate"
          icon={TrendingDown}
          iconColor="text-green-400"
        />
        <StatCard
          title="Upload Speed"
          value={uploadSpeedStr}
          description="Live upload rate"
          icon={TrendingUp}
          iconColor="text-blue-400"
        />
        <StatCard
          title="Total Downloaded"
          value={totalDownloadedStr}
          description="Total data downloaded"
          icon={HardDrive}
          iconColor="text-purple-400"
        />
        <StatCard
          title="Active Peers"
          value={String(data?.ActivePeers || 0)}
          description="Connected peers"
          icon={Users}
          iconColor="text-orange-400"
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <BandwidthChart 
          speedHistory={speedHistory}
          downloadSpeed={downloadSpeedStr}
          uploadSpeed={uploadSpeedStr}
        />
        <SessionStats 
          data={data}
          connectionStatus={connectionStatus}
          lastUpdate={lastUpdate}
        />
      </div>

      <NetworkInfo 
        data={data}
        connectionStatus={connectionStatus}
        lastUpdate={lastUpdate}
      />
    </div>
  );
}