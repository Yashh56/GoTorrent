'use client'

import Settings from '@/components/Settings'
import Sidebar from '@/components/Sidebar'
import React, { useState } from 'react'

const page = () => {
    const [activeView, setActiveView] = useState('settings')
  return (
       <div className="min-h-screen bg-gray-900 text-white">
          <div className="flex">
            <Sidebar activeView={activeView} setActiveView={setActiveView} />
            <main className="flex-1 p-6">
              <div className="mb-8">
                <h1 className="text-3xl font-bold mb-2">GoTorrent Dashboard</h1>
                <p className="text-gray-400"></p>
              </div>
            <Settings />
            </main>
          </div>
        </div>
  )
}

export default page