import { useState, useEffect } from 'react';
import { useRouter } from 'next/router';
import Sidebar from '@/components/Sidebar';
import ChatWindow from '@/components/ChatWindow';
import { useSocket } from '@/hooks/useSocket';

export default function Chat() {
  const [selectedConversation, setSelectedConversation] = useState(null);
  const { socket, connected } = useSocket();
  const router = useRouter();

  useEffect(() => {
    // Check if user is logged in
    const token = localStorage.getItem('token');
    if (!token) {
      router.push('/');
      return;
    }

    // Set page title
    document.title = 'Messages - Chat App';
  }, [router]);

  return (
    <div className="h-screen flex bg-gray-100">
      <Sidebar 
        onSelectConversation={setSelectedConversation}
        selectedConversation={selectedConversation}
      />
      <ChatWindow 
        selectedConversation={selectedConversation}
        socket={socket}
      />
      
      {/* Connection Status */}
      <div className={`fixed top-4 right-4 px-3 py-1 rounded-full text-sm font-medium transition-all duration-200 ${connected ? 'bg-green-100 text-green-800 shadow-sm' : 'bg-red-100 text-red-800 shadow-sm'}`}>
        <div className="flex items-center space-x-1">
          <div className={`w-2 h-2 rounded-full ${connected ? 'bg-green-500' : 'bg-red-500'}`}></div>
          <span>{connected ? 'Connected' : 'Disconnected'}</span>
        </div>
      </div>
    </div>
  );
}
