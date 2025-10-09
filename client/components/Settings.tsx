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
  SettingsIcon,
  Users,
  HardDrive,
  Shield,
  Bell
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useSettings } from '@/context/settingsContext';

interface Settings {
  downloadPath: string;
  maxDownloadSpeed: number;
  maxUploadSpeed: number;
  maxActiveTorrents: number;
  maxActiveDownloads: number;
  port: number;
  enableDHT: boolean;
  enablePEX: boolean;
  enableEncryption: boolean;
  autoStartTorrents: boolean;
  minimizeToTray: boolean;
}

interface Feedback {
  type: 'success' | 'error' | 'info';
  message: string;
}

export default function Settings() {
  const [settings, setSettings] = useState<Settings>({
    downloadPath: '/home/user/Downloads',
    maxDownloadSpeed: 0,
    maxUploadSpeed: 1000,
    maxActiveTorrents: 10,
    maxActiveDownloads: 5,
    port: 6881,
    enableDHT: true,
    enablePEX: true,
    enableEncryption: true,
    autoStartTorrents: true,
    minimizeToTray: false
  });

  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const [isLoading, setIsLoading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // Get notification settings from context
  const settingsContext = useSettings();
  const notificationsEnabled = settingsContext?.notificationsEnabled ?? true;
  const setNotificationsEnabled = settingsContext?.setNotificationsEnabled;

  // Request notification permission when enabling
  const handleToggleNotifications = async () => {
    if (!setNotificationsEnabled) return;

    if (!notificationsEnabled) {
      // Enabling - request permission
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
      // Disabling
      setNotificationsEnabled(false);
      showFeedback('info', 'Notifications disabled.');
    }
  };

  const stats = {
    totalDownloaded: '2.4 TB',
    totalUploaded: '1.8 TB',
    sessionDownloaded: '156.7 GB',
    sessionUploaded: '89.3 GB',
    torrentsInHistory: 247,
    diskCacheSize: '64 MB'
  };

  const showFeedback = (type: Feedback['type'], message: string) => {
    setFeedback({ type, message });
    setTimeout(() => setFeedback(null), 5000);
  };

  const handleSaveSettings = async () => {
    setIsLoading(true);
    try {
      await new Promise(resolve => setTimeout(resolve, 1000));
      // await axios.post('/api/settings', settings);
      showFeedback('success', 'Settings saved successfully!');
    } catch (error) {
      showFeedback('error', 'Failed to save settings. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };

  const handleClearHistory = async () => {
    if (!confirm('Are you sure you want to clear all torrent history? This action cannot be undone.')) {
      return;
    }

    setIsLoading(true);
    try {
      await new Promise(resolve => setTimeout(resolve, 1500));
      showFeedback('success', 'Torrent history cleared successfully!');
    } catch (error) {
      showFeedback('error', 'Failed to clear history. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };

  const handleSelectFolder = () => {
    const mockPath = '/home/user/NewDownloads';
    setSettings(prev => ({ ...prev, downloadPath: mockPath }));
    showFeedback('info', `Download folder updated to: ${mockPath}`);
  };

  const handleResetSettings = () => {
    if (!confirm('Reset all settings to default values?')) {
      return;
    }

    setSettings({
      downloadPath: '/home/user/Downloads',
      maxDownloadSpeed: 0,
      maxUploadSpeed: 1000,
      maxActiveTorrents: 10,
      maxActiveDownloads: 5,
      port: 6881,
      enableDHT: true,
      enablePEX: true,
      enableEncryption: true,
      autoStartTorrents: true,
      minimizeToTray: false
    });

    showFeedback('success', 'Settings reset to defaults!');
  };

  const updateSetting = <K extends keyof Settings>(key: K, value: Settings[K]) => {
    setSettings(prev => ({ ...prev, [key]: value }));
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
                            value={settings.downloadPath}
                            onChange={(e) => updateSetting('downloadPath', e.target.value)}
                            className="flex-1 bg-gray-800/50 border-gray-600 text-white"
                            placeholder="/path/to/downloads"
                          />
                          <Button
                            onClick={handleSelectFolder}
                            variant="outline"
                            className="border-gray-600 text-gray-300 hover:bg-gray-700 hover:text-white"
                          >
                            <FolderOpen className="h-4 w-4 mr-2" />
                            Browse
                          </Button>
                        </div>
                        <p className="text-sm text-gray-400">Choose where completed downloads will be saved</p>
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
                            typeof Notification !== "undefined" &&
                            Notification.permission === "denied" && (
                              <div className="p-3 bg-red-900/20 border border-red-500/50 rounded-lg">
                                <p className="text-sm text-red-400">
                                  Notifications are blocked. Please enable them in your browser settings.
                                </p>
                              </div>
                            )}

                          {/* {notificationsEnabled && 'Notification' in window && Notification.permission === 'denied' && (
                            <div className="p-3 bg-red-900/20 border border-red-500/50 rounded-lg">
                              <p className="text-sm text-red-400">
                                Notifications are blocked. Please enable them in your browser settings.
                              </p>
                            </div>
                          )} */}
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
                          <Button
                            onClick={handleClearHistory}
                            disabled={isLoading}
                            className="bg-red-600 hover:bg-red-700 text-white border-0"
                          >
                            {isLoading ? (
                              <>
                                <RefreshCw className="h-4 w-4 mr-2 animate-spin" />
                                Clearing History...
                              </>
                            ) : (
                              <>
                                <Trash2 className="h-4 w-4 mr-2" />
                                Clear All History
                              </>
                            )}
                          </Button>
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
                          <Button
                            onClick={handleResetSettings}
                            variant="outline"
                            className="border-yellow-600 text-yellow-400 hover:bg-yellow-900/20"
                          >
                            <RefreshCw className="h-4 w-4 mr-2" />
                            Reset to Defaults
                          </Button>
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
                    <span className="text-blue-400 font-semibold">{stats.totalDownloaded}</span>
                  </div>
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">Total Uploaded</span>
                    <span className="text-green-400 font-semibold">{stats.totalUploaded}</span>
                  </div>
                  <div className="flex justify-between items-center">
                    <span className="text-gray-400 text-sm">Torrents in History</span>
                    <span className="text-purple-400 font-semibold">{stats.torrentsInHistory}</span>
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