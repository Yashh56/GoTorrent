"use client";

import { useState, useRef, useEffect } from 'react';
import {
  Folder,
  Trash2,
  Save,
  RefreshCw,
  AlertTriangle,
  CheckCircle,
  Info,
  FolderOpen,
  Database,
  Zap,
  Settings as SettingsIcon,
  HardDrive,
  Bell,
  Computer
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useSettings } from '@/context/settingsContext';
import axios from 'axios';
import { Dialog } from './Dialog';
import { toast } from 'sonner';

interface Settings {
  downloadPath: string;
}

interface Feedback {
  type: 'success' | 'error' | 'info';
  message: string;
}

const API_BASE_URL = 'http://localhost:8080';

export default function Settings() {
  const [settings, setSettings] = useState<Settings>({ downloadPath: '' });
  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const [isFetching, setIsFetching] = useState(true);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [totalDownloaded, setTotalDownloaded] = useState(0);
  const [torrentsInHistory, setTorrentsInHistory] = useState(0);
  const [dhtEnabled, setDhtEnabled] = useState(true);
  const settingsContext = useSettings();
  const notificationsEnabled = settingsContext?.notificationsEnabled ?? true;
  const setNotificationsEnabled = settingsContext?.setNotificationsEnabled;

  const showFeedback = (type: Feedback['type'], message: string) => {
    setFeedback({ type, message });
    setTimeout(() => setFeedback(null), 5000);
  };

  // Fetch current download path on mount
  useEffect(() => {
    const fetchSettings = async () => {
      try {
        const response = await axios.get<{ Path: string }>(`${API_BASE_URL}/settings/download-path`);
        console.log(response)
        const res = await axios.get<{ totalDownloaded: number; totalRows: number }>(`${API_BASE_URL}/quick-stats`);
        console.log(res.data)
        const res3 = await axios.get<{ Enabled: boolean }>(`${API_BASE_URL}/settings/dht`);
        console.log(res3.data)
        setTotalDownloaded(res.data.totalDownloaded);
        setTorrentsInHistory(res.data.totalRows);
        setSettings({ downloadPath: response.data.Path });
        setDhtEnabled(res3.data.Enabled);
      } catch (error) {
        console.error('Failed to fetch settings:', error);
        showFeedback('error', 'Could not load current settings from the server.');
      } finally {
        setIsFetching(false);
      }
    };
    fetchSettings();
  }, []);

  // Handle notification toggle
  const handleToggleNotifications = async () => {
    if (!setNotificationsEnabled) return;

    if (!notificationsEnabled) {
      if ('Notification' in window) {
        const permission = await Notification.requestPermission();
        if (permission === 'granted') {
          setNotificationsEnabled(true);
          showFeedback('success', 'Notifications enabled successfully!');
        } else if (permission === 'denied') {
          showFeedback('error', 'Notification permission denied. Please enable in browser settings.');
        }
      } else {
        showFeedback('error', 'This browser does not support notifications.');
      }
    } else {
      setNotificationsEnabled(false);
      showFeedback('info', 'Notifications disabled.');
    }
  };



  const handleFolderChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files && files.length > 0) {
      // Get the path from the first file's webkitRelativePath or path
      const file = files[0];
      let folderPath = '';

      // Try to extract folder path
      if ('webkitRelativePath' in file && file.webkitRelativePath) {
        const parts = file.webkitRelativePath.split('/');
        folderPath = parts.slice(0, -1).join('/');
      } else if ('path' in file) {
        folderPath = (file as any).path;
      }

      if (folderPath) {
        setSettings(prev => ({ ...prev, downloadPath: folderPath }));
        showFeedback('info', `Download folder selected: ${folderPath}`);
      } else {
        showFeedback('info', 'Please enter the folder path manually or use the text input.');
      }
    }
  };

  // Handle clear history
  const handleClearHistory = async () => {
    setIsLoading(true);
    try {
      await axios.delete(`${API_BASE_URL}/history/clear`);
      showFeedback('success', 'Torrent history cleared successfully!');
      toast.success('All torrent history has been cleared.');
    } catch (error: any) {
      const errorMessage = error.response?.data?.error || 'Failed to clear history. Please try again.';
      showFeedback('error', errorMessage);
    } finally {
      setIsLoading(false);
    }
  };

  // Handle reset settings
  const handleResetSettings = async () => {
    setIsLoading(true);
    try {
      await axios.post(`${API_BASE_URL}/settings/reset`);
      // Fetch updated settings after reset
      const response = await axios.get<{ path: string }>(`${API_BASE_URL}/settings/download-path`);
      setSettings({ downloadPath: response.data.path });
      showFeedback('success', 'Settings reset to defaults!');
      toast.success('Settings have been reset to default values.');
    } catch (error: any) {
      const errorMessage = error.response?.data?.error || 'Failed to reset settings. Please try again.';
      showFeedback('error', errorMessage);
    } finally {
      setIsLoading(false);
    }
  };

  // Handle save settings
  const handleSaveSettings = async () => {
    if (!settings.downloadPath.trim()) {
      showFeedback('error', 'Download path cannot be empty.');
      return;
    }

    setIsLoading(true);
    try {
      await axios.post(`${API_BASE_URL}/settings/download-path`, {
        path: settings.downloadPath,
      });
      showFeedback('success', 'Download path saved successfully!');
    } catch (error: any) {
      const errorMessage = error.response?.data?.error || 'Failed to save settings. Please try again.';
      showFeedback('error', errorMessage);
    } finally {
      setIsLoading(false);
    }
  };

  const handleDHTToggle = async () => {
    setIsLoading(true);
    try {
      const res = await axios.post(`${API_BASE_URL}/settings/dht`, {
        Enabled: !dhtEnabled,
      });
      setDhtEnabled(!dhtEnabled);
      showFeedback('success', `DHT Network ${!dhtEnabled ? 'enabled' : 'disabled'} successfully!`);
    } catch (error: any) {
      const errorMessage = error.response?.data?.error || 'Failed to update DHT setting. Please try again.';
      showFeedback('error', errorMessage);
    }
  }

  const formatBytes = (bytes: number, decimals = 2) => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-gray-900 via-gray-800 to-gray-900 p-6">
      <div className="max-w-7xl mx-auto space-y-8">
        <div className="text-center space-y-4">
          <h1 className="text-4xl font-bold bg-gradient-to-r from-blue-400 via-purple-500 to-cyan-400 bg-clip-text text-transparent">
            Settings & Preferences
          </h1>
          <p className="text-gray-400 text-lg">Configure your BitTorrent client to optimize your experience</p>
        </div>

        {feedback && (
          <div className={`max-w-4xl mx-auto p-4 rounded-xl flex items-center gap-3 text-sm font-medium transition-all duration-300 ${feedback.type === 'success'
            ? 'bg-green-500/20 text-green-300 border border-green-500/30'
            : feedback.type === 'error'
              ? 'bg-red-500/20 text-red-300 border border-red-500/30'
              : 'bg-blue-500/20 text-blue-300 border border-blue-500/30'
            }`}>
            {feedback.type === 'success' && <CheckCircle className="h-5 w-5" />}
            {feedback.type === 'error' && <AlertTriangle className="h-5 w-5" />}
            {feedback.type === 'info' && <Info className="h-5 w-5" />}
            {feedback.message}
          </div>
        )}

        <div className="grid lg:grid-cols-4 gap-8">
          <div className="lg:col-span-3">
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50 shadow-2xl">
              <CardHeader>
                <CardTitle className="flex items-center gap-3 text-2xl text-white">
                  <div className="p-2 bg-gradient-to-r from-blue-500 to-purple-500 rounded-lg">
                    <SettingsIcon className="h-6 w-6 text-white" />
                  </div>
                  Configuration
                </CardTitle>
              </CardHeader>
              <CardContent>
                <Tabs defaultValue="general" className="space-y-6">
                  <TabsList className="grid w-full grid-cols-2 bg-gray-700/50 p-1">
                    <TabsTrigger value="general" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
                      <SettingsIcon className="h-4 w-4 mr-2" />
                      General
                    </TabsTrigger>
                    <TabsTrigger value="advanced" className="data-[state=active]:bg-gradient-to-r data-[state=active]:from-blue-500 data-[state=active]:to-purple-500">
                      <Zap className="h-4 w-4 mr-2" />
                      Advanced
                    </TabsTrigger>
                  </TabsList>

                  <TabsContent value="general" className="space-y-6">
                    <div className="grid gap-6">
                      <div className="space-y-3">
                        <Label className="text-gray-300 text-lg font-medium flex items-center gap-2">
                          <Folder className="h-5 w-5 text-blue-400" />
                          Download Folder
                        </Label>
                        <div className="flex gap-3">
                          <Input
                            value={isFetching ? 'Loading...' : settings.downloadPath}
                            onChange={(e) => setSettings(prev => ({ ...prev, downloadPath: e.target.value }))}
                            disabled={isFetching}
                            className="flex-1 bg-gray-800/50 border-gray-600 text-white"
                            placeholder="/path/to/downloads"
                          />
                          <input
                            ref={fileInputRef}
                            type="file"
                            /* @ts-ignore */
                            webkitdirectory=""
                            directory=""
                            multiple
                            onChange={handleFolderChange}
                            className="hidden"
                          />
                        </div>
                        <p className="text-sm text-gray-400">Choose where completed downloads will be saved</p>
                        <Button
                          onClick={handleSaveSettings}
                          disabled={isLoading || isFetching || !settings?.downloadPath?.trim()}
                          className="bg-gradient-to-r from-blue-500 to-purple-500 hover:from-blue-600 hover:to-purple-600"
                        >
                          {isLoading ? (
                            <>
                              <RefreshCw className="h-4 w-4 mr-2 animate-spin" />
                              Saving...
                            </>
                          ) : (
                            <>
                              <Save className="h-4 w-4 mr-2" />
                              Save Download Path
                            </>
                          )}
                        </Button>
                      </div>

                      <div className="space-y-3">
                        <Label className="text-gray-300 text-lg font-medium flex items-center gap-2">
                          <Bell className="h-5 w-5 text-yellow-400" />
                          Notifications
                        </Label>
                        <div className="space-y-4">
                          <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-xl border border-gray-700/50">
                            <div>
                              <p className="text-white font-medium">Show notifications</p>
                              <p className="text-sm text-gray-400">Display desktop notifications for completed downloads</p>
                            </div>
                            <Button
                              onClick={handleToggleNotifications}
                              variant={notificationsEnabled ? "default" : "outline"}
                              size="sm"
                              className={
                                notificationsEnabled
                                  ? "bg-blue-600 hover:bg-blue-700"
                                  : "border-gray-600 hover:bg-gray-700"
                              }
                            >
                              {notificationsEnabled ? "Enabled" : "Disabled"}
                            </Button>
                          </div>

                          {!notificationsEnabled && (
                            <div className="p-3 bg-gray-700/30 border border-gray-600/50 rounded-lg">
                              <p className="text-sm text-gray-400">
                                Enable notifications to receive alerts when downloads complete
                              </p>
                            </div>
                          )}

                          {notificationsEnabled &&
                            typeof window !== "undefined" &&
                            "Notification" in window &&
                            Notification.permission === "denied" && (
                              <div className="p-3 bg-red-900/20 border border-red-500/50 rounded-lg">
                                <p className="text-sm text-red-400">
                                  Notifications are blocked. Please enable them in your browser settings.
                                </p>
                              </div>
                            )}
                        </div>
                      </div>
                      <div className="space-y-3">
                        <Label className="text-gray-300 text-lg font-medium flex items-center gap-2">
                          <Computer className="h-5 w-5 text-yellow-400" />
                          DHT Network
                        </Label>
                        <div className="space-y-4">
                          <div className="flex items-center justify-between p-4 bg-gray-800/30 rounded-xl border border-gray-700/50">
                            <div>
                              <p className="text-white font-medium">Enable DHT Network</p>
                              <p className="text-sm text-gray-400">Allow the app to use the DHT network for improved peer discovery</p>
                            </div>
                            <Button
                              onClick={handleDHTToggle}
                              variant={dhtEnabled ? "default" : "outline"}
                              size="sm"
                              className={
                                dhtEnabled
                                  ? "bg-blue-600 hover:bg-blue-700"
                                  : "border-gray-600 hover:bg-gray-700"
                              }
                            >
                              {dhtEnabled ? "Enabled" : "Disabled"}
                            </Button>
                          </div>

                          {!notificationsEnabled && (
                            <div className="p-3 bg-gray-700/30 border border-gray-600/50 rounded-lg">
                              <p className="text-sm text-gray-400">
                                Enable notifications to receive alerts when downloads complete
                              </p>
                            </div>
                          )}

                          {notificationsEnabled &&
                            typeof window !== "undefined" &&
                            "Notification" in window &&
                            Notification.permission === "denied" && (
                              <div className="p-3 bg-red-900/20 border border-red-500/50 rounded-lg">
                                <p className="text-sm text-red-400">
                                  Notifications are blocked. Please enable them in your browser settings.
                                </p>
                              </div>
                            )}
                        </div>
                      </div>
                    </div>
                  </TabsContent>

                  <TabsContent value="advanced" className="space-y-6">
                    <div className="space-y-6">
                      <div className="space-y-4">
                        <Label className="text-gray-300 text-lg font-medium flex items-center gap-2">
                          <Database className="h-5 w-5 text-red-400" />
                          Data Management
                        </Label>

                        <div className="bg-red-500/10 border border-red-500/30 rounded-xl p-6 space-y-4">
                          <div className="flex items-start gap-3">
                            <AlertTriangle className="h-5 w-5 text-red-400 mt-0.5" />
                            <div className="space-y-2">
                              <h3 className="text-red-300 font-semibold">Clear Torrent History</h3>
                              <p className="text-sm text-gray-400">
                                This will permanently delete all torrent history, including completed downloads,
                                statistics, and tracking data. This action cannot be undone.
                              </p>
                            </div>
                          </div>
                          <Dialog
                            title="Confirm Clear History"
                            description="Are you sure you want to clear all torrent history? This action cannot be undone."
                            triggerText='Clear All History'
                            triggerAction={handleClearHistory}
                            actionText='Clear'
                            cancelText='Cancel'
                            triggerVariant='destructive'
                          />
                        </div>
                      </div>

                      <div className="space-y-4">
                        <Label className="text-gray-300 text-lg font-medium flex items-center gap-2">
                          <RefreshCw className="h-5 w-5 text-yellow-400" />
                          Reset Configuration
                        </Label>

                        <div className="bg-yellow-500/10 border border-yellow-500/30 rounded-xl p-6 space-y-4">
                          <div className="flex items-start gap-3">
                            <Info className="h-5 w-5 text-yellow-400 mt-0.5" />
                            <div className="space-y-2">
                              <h3 className="text-yellow-300 font-semibold">Reset All Settings</h3>
                              <p className="text-sm text-gray-400">
                                This will restore all settings to their default values. Your download history
                                and torrent files will not be affected.
                              </p>
                            </div>
                          </div>
                          <Dialog
                            title="Confirm Reset Settings"
                            description="Are you sure you want to reset all settings to default values? This action cannot be undone."
                            triggerText='Reset Settings'
                            triggerAction={handleResetSettings}
                            actionText='Reset'
                            cancelText='Cancel'
                            triggerVariant='destructive'
                          />
                        </div>
                      </div>
                    </div>
                  </TabsContent>
                </Tabs>
              </CardContent>
            </Card>
          </div>

          <div className="space-y-6">
            <Card className="bg-gray-800/40 backdrop-blur-sm border-gray-700/50">
              <CardHeader>
                <CardTitle className="text-white text-lg">All-Time Statistics</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="space-y-3">
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">Total Downloaded</span>
                    <span className="text-blue-400 font-semibold">{formatBytes(totalDownloaded)}</span>
                  </div>
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">Torrents in History</span>
                    <span className="text-purple-400 font-semibold">{torrentsInHistory}</span>
                  </div>
                </div>
              </CardContent>
            </Card>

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