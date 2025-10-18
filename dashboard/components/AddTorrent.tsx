"use client";

import { useState, useRef, useEffect } from 'react';
import {
  Upload,
  Link,
  Plus,
  Loader2,
  CheckCircle,
  AlertTriangle,
  FileText,
  Zap,
  Users,
  HardDrive,
  ArrowDown,
  ArrowUp,
  X,
  Copy
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import axios from 'axios';
interface Feedback {
  type: 'success' | 'error' | 'info';
  message: string;
}

interface RecentTorrent {
  Name: string;
  BytesDownloaded: number;
  Status: string;
  Updated_at: string;
}

export default function AddTorrent() {
  const [magnetLink, setMagnetLink] = useState('');
  const [dragOver, setDragOver] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [recentTorrents, setRecentTorrents] = useState<RecentTorrent[]>([]);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [totalTorrents, setTotalTorrents] = useState(0);
  const [activeDownloads, setActiveDownloads] = useState(0);
  const [totalSize, setTotalSize] = useState(0);
  const [downloadSpeed, setDownloadSpeed] = useState(0);

  const addTorrent = async (payload: FormData | { PathOrMagnet: string }) => {
    setIsLoading(true);
    setFeedback(null);

    // Simulate API call delay
    await new Promise(resolve => setTimeout(resolve, 1500));

    try {
      const config = payload instanceof FormData
        ? {}
        : { headers: { 'Content-Type': 'application/json' } };

      const response = await axios.post('http://localhost:8080/torrents/add', payload, config);

      setFeedback({
        type: 'success',
        message: `Successfully added torrent: ${response.data.Name || selectedFile?.name || "Unknown Torrent"}`
      });


      // Reset form
      setMagnetLink('');
      setSelectedFile(null);
      if (fileInputRef.current) {
        fileInputRef.current.value = '';
      }
    } catch (error: any) {
      const errorMessage = error.response?.data?.error || error.message || 'An unknown error occurred.';
      setFeedback({ type: 'error', message: `Failed to add torrent: ${errorMessage}` });
    } finally {
      setIsLoading(false);
      setTimeout(() => setFeedback(null), 5000);
    }
  };

  const handleFiles = (files: File[]) => {
    if (files.length === 0) return;

    const file = files[0];
    if (!file.name.endsWith('.torrent')) {
      setFeedback({
        type: 'error',
        message: 'Invalid file type. Please select a .torrent file.'
      });
      setTimeout(() => setFeedback(null), 5000);
      return;
    }

    setSelectedFile(file);
    setFeedback({
      type: 'info',
      message: `Selected: ${file.name} (${(file.size / 1024).toFixed(1)} KB)`
    });

    const formData = new FormData();
    formData.append('torrentfile', file);
    addTorrent(formData);
  };

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(true);
  };

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    handleFiles(Array.from(e.dataTransfer.files));
  };

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    handleFiles(Array.from(e.target.files || []));
  };

  const handleMagnetSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!magnetLink.startsWith('magnet:?')) {
      setFeedback({
        type: 'error',
        message: 'Invalid magnet link format. Must start with "magnet:?"'
      });
      setTimeout(() => setFeedback(null), 5000);
      return;
    }
    addTorrent({ PathOrMagnet: magnetLink });
  };

  const clearSelectedFile = () => {
    setSelectedFile(null);
    if (fileInputRef.current) {
      fileInputRef.current.value = '';
    }
    setFeedback(null);
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    setFeedback({ type: 'success', message: 'Copied to clipboard!' });
    setTimeout(() => setFeedback(null), 2000);
  };

  useEffect(() => {
    const getRecentTorrents = async () => {
      try {
        const res = await axios.get('http://localhost:8080/torrents/recent');
        setRecentTorrents(res.data);
        setTotalTorrents(res.data.length);
      } catch (error) {
        console.log(error)
      }
    }
    getRecentTorrents();
    const getQuickStats = async () => {
      try {
        
        const res2 = await axios.get('http://localhost:8080/quick-stats');
        
        setActiveDownloads(res2.data.activeDownloads);
        setTotalSize(res2.data.totalDownloaded);
        setDownloadSpeed(res2.data.totalDownloadSpeed);
      } catch (error) {
        console.log(error)
      }
    }

    const interval = setInterval(getQuickStats, 1000);

    // Cleanup interval on unmount
    return () => clearInterval(interval);
  }, [])


  const formatBytes = (bytes: number, decimals = 2) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
  };

  const formatTimeAgo = (dateString: string) => {
    const date = new Date(dateString);
    const now = new Date();
    const seconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    let interval = Math.floor(seconds / 31536000);
    if (interval >= 1) return `${interval} year${interval > 1 ? 's' : ''} ago`;

    interval = Math.floor(seconds / 2592000);
    if (interval >= 1) return `${interval} month${interval > 1 ? 's' : ''} ago`;

    interval = Math.floor(seconds / 86400);
    if (interval >= 1) return `${interval} day${interval > 1 ? 's' : ''} ago`;

    interval = Math.floor(seconds / 3600);
    if (interval >= 1) return `${interval} hour${interval > 1 ? 's' : ''} ago`;

    interval = Math.floor(seconds / 60);
    if (interval >= 1) return `${interval} minute${interval > 1 ? 's' : ''} ago`;

    return 'Just now';
  }


  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900 p-6">
      <div className="max-w-6xl mx-auto space-y-8">

        {/* Header */}
        <div className="text-center space-y-4">
          <h1 className="text-4xl font-bold bg-gradient-to-r from-green-400 via-blue-500 to-purple-600 bg-clip-text text-transparent">
            Add Torrent
          </h1>
          <p className="text-gray-400 text-lg">Upload torrent files or paste magnet links to start downloading</p>
        </div>

        <div className="grid lg:grid-cols-3 gap-8">
          {/* Main Add Torrent Card */}
          <div className="lg:col-span-2">
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50 shadow-2xl">
              <CardHeader className="pb-6">
                <CardTitle className="flex items-center gap-3 text-2xl text-white">
                  <div className="p-2 bg-gradient-to-r from-green-500 to-blue-500 rounded-lg">
                    <Plus className="h-6 w-6 text-white" />
                  </div>
                  Add New Torrent
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-6">
                <Tabs defaultValue="file" className="w-full">
                  <TabsList className="grid w-full grid-cols-1 bg-gray-700/50 p-1">
                    <TabsTrigger
                      value="file"
                      className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-green-500 data-[state=active]:to-blue-500 data-[state=active]:text-white transition-all duration-200"
                    >
                      <FileText className="h-4 w-4 mr-2" />
                      Torrent File
                    </TabsTrigger>
                  </TabsList>

                  <TabsContent value="file" className="space-y-6 pt-6">
                    <div
                      className={`relative border-2 border-dashed rounded-2xl p-12 text-center transition-all duration-300 ${dragOver
                        ? 'border-green-500 bg-green-500/10 scale-[1.02]'
                        : 'border-gray-600 hover:border-gray-500 hover:bg-gray-800/20'
                        }`}
                      onDragOver={handleDragOver}
                      onDragLeave={handleDragLeave}
                      onDrop={handleDrop}
                    >
                      {isLoading ? (
                        <div className="space-y-4">
                          <Loader2 className="h-16 w-16 text-blue-500 mx-auto animate-spin" />
                          <p className="text-gray-300 text-lg">Processing torrent file...</p>
                        </div>
                      ) : selectedFile ? (
                        <div className="space-y-4">
                          <div className="flex items-center justify-center gap-4">
                            <FileText className="h-12 w-12 text-green-500" />
                            <div className="text-left">
                              <p className="text-white font-semibold">{selectedFile.name}</p>
                              <p className="text-gray-400">{(selectedFile.size / 1024).toFixed(1)} KB</p>
                            </div>
                            <Button
                              onClick={clearSelectedFile}
                              variant="outline"
                              size="sm"
                              className="border-red-600/50 text-red-400 hover:bg-red-900/20"
                            >
                              <X className="h-4 w-4" />
                            </Button>
                          </div>
                        </div>
                      ) : (
                        <div className="space-y-6">
                          <Upload className="h-16 w-16 text-gray-400 mx-auto" />
                          <div className="space-y-2">
                            <p className="text-gray-300 text-lg">
                              Drag and drop a .torrent file here
                            </p>
                            <p className="text-gray-500">or</p>
                          </div>
                          <Label htmlFor="file-upload" className="cursor-pointer">
                            <Button
                              asChild
                              size="lg"
                              className="bg-gradient-to-r from-green-600 to-blue-600 hover:from-green-700 hover:to-blue-700 text-white border-0"
                              disabled={isLoading}
                            >
                              <span>
                                <Upload className="h-5 w-5 mr-2" />
                                Browse Files
                              </span>
                            </Button>
                            <Input
                              ref={fileInputRef}
                              id="file-upload"
                              type="file"
                              accept=".torrent"
                              className="hidden"
                              onChange={handleFileSelect}
                              disabled={isLoading}
                            />
                          </Label>
                        </div>
                      )}
                    </div>
                  </TabsContent>


                </Tabs>

                {/* Feedback Display */}
                {feedback && (
                  <div className={`p-4 rounded-xl flex items-center gap-3 text-sm font-medium transition-all duration-300 ${feedback.type === 'success'
                    ? 'bg-green-500/20 text-green-300 border border-green-500/30'
                    : feedback.type === 'error'
                      ? 'bg-red-500/20 text-red-300 border border-red-500/30'
                      : 'bg-blue-500/20 text-blue-300 border border-blue-500/30'
                    }`}>
                    {feedback.type === 'success' && <CheckCircle className="h-5 w-5" />}
                    {feedback.type === 'error' && <AlertTriangle className="h-5 w-5" />}
                    {feedback.type === 'info' && <FileText className="h-5 w-5" />}
                    {feedback.message}
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          {/* Sidebar */}
          <div className="space-y-6">
            {/* Stats Card */}
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50">
              <CardHeader>
                <CardTitle className="text-white text-lg">Quick Stats</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="grid grid-cols-2 gap-4">
                  <div className="bg-gray-800/50 rounded-xl p-3 text-center">
                    <HardDrive className="h-6 w-6 text-blue-400 mx-auto mb-1" />
                    <p className="text-2xl font-bold text-white">{totalTorrents}</p>
                    <p className="text-xs text-gray-400">Total</p>
                  </div>
                  <div className="bg-gray-800/50 rounded-xl p-3 text-center">
                    <ArrowDown className="h-6 w-6 text-green-400 mx-auto mb-1" />
                    <p className="text-2xl font-bold text-white">{activeDownloads}</p>
                    <p className="text-xs text-gray-400">Active</p>
                  </div>
                </div>
                <div className="space-y-2">
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">Size</span>
                    <span className="text-white font-semibold">{totalSize > 0 ? formatBytes(totalSize) : 0}</span>
                  </div>
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">↓ Speed</span>
                    <span className="text-green-400 font-semibold">{downloadSpeed > 0 ? formatBytes(downloadSpeed) : 0} MB/s</span>
                  </div>
                </div>
              </CardContent>
            </Card>

            {/* Recent Torrents */}
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50">
              <CardHeader>
                <CardTitle className="text-white text-lg">Recent Additions</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                {recentTorrents.map((torrent, index) => (
                  <div key={index} className="bg-gray-800/50 rounded-xl p-3 space-y-1">
                    <div className="flex justify-between items-start">
                      <p className="text-white text-sm font-medium truncate flex-1">{torrent.Name}</p>
                      <Button
                        onClick={() => copyToClipboard(torrent.Name)}
                        variant="ghost"
                        size="sm"
                        className="h-6 w-6 p-0 ml-2"
                      >
                        <Copy className="h-3 w-3" />
                      </Button>
                    </div>
                    <div className="flex justify-between text-xs">
                      <span className="text-gray-400">{formatBytes(torrent.BytesDownloaded)}</span>
                      <span className="text-gray-500">{formatTimeAgo(torrent.Updated_at)}</span>
                    </div>
                  </div>
                ))}
              </CardContent>
            </Card>

            {/* Quick Actions */}
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50">
              <CardHeader>
                <CardTitle className="text-white text-lg">Quick Actions</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <Button
                  variant="outline"
                  className="w-full justify-start border-gray-600 hover:bg-gray-700"
                  onClick={() => window.open('/', '_blank')}
                >
                  <HardDrive className="h-4 w-4 mr-2" />
                  View All Torrents
                </Button>

              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}