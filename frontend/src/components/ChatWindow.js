import { useState, useEffect, useRef } from 'react';
import { chat } from '@/utils/api';

export default function ChatWindow({ selectedConversation, socket }) {
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState('');
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef(null);
  const inputRef = useRef(null);
  const currentUser = JSON.parse(localStorage.getItem('user') || '{}');

  useEffect(() => {
    if (selectedConversation) {
      loadMessages();
      inputRef.current?.focus();
    }
  }, [selectedConversation]);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  useEffect(() => {
    if (socket) {
      socket.onmessage = (event) => {
        const message = JSON.parse(event.data);
        if (message.type === 'new_message' && message.data.conversation_id === selectedConversation?.id) {
          setMessages(prev => [...prev, message.data]);
        }
      };
    }
  }, [socket, selectedConversation]);

  const loadMessages = async () => {
    if (!selectedConversation) return;
    
    try {
      setLoading(true);
      const response = await chat.getMessages(selectedConversation.id);
      setMessages(response.data.messages || []);
    } catch (error) {
      console.error('Error loading messages:', error);
    } finally {
      setLoading(false);
    }
  };

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  const handleSendMessage = async (e) => {
    e.preventDefault();
    if (!newMessage.trim() || !selectedConversation || loading) return;

    const messageContent = newMessage.trim();
    setNewMessage('');
    setLoading(true);

    try {
      const response = await chat.sendMessage({
        conversation_id: selectedConversation.id,
        content: messageContent
      });

      const sentMessage = response.data.data;
      setMessages(prev => [...prev, sentMessage]);

      // Send via WebSocket for real-time updates
      if (socket) {
        socket.send(JSON.stringify({
          type: 'new_message',
          data: sentMessage
        }));
      }
    } catch (error) {
      console.error('Error sending message:', error);
      setNewMessage(messageContent); // Restore message on error
    } finally {
      setLoading(false);
    }
  };

  const formatTime = (timestamp) => {
    return new Date(timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  };

  const formatDate = (timestamp) => {
    const date = new Date(timestamp);
    const today = new Date();
    const yesterday = new Date(today);
    yesterday.setDate(yesterday.getDate() - 1);

    if (date.toDateString() === today.toDateString()) {
      return 'Today';
    } else if (date.toDateString() === yesterday.toDateString()) {
      return 'Yesterday';
    } else {
      return date.toLocaleDateString();
    }
  };

  if (!selectedConversation) {
    return (
      <div className="flex-1 flex items-center justify-center bg-gray-50">
        <div className="text-center max-w-md">
          <div className="w-20 h-20 bg-gray-200 rounded-full mx-auto mb-6 flex items-center justify-center">
            <svg className="w-10 h-10 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z" />
            </svg>
          </div>
          <h3 className="text-xl font-semibold text-gray-900 mb-2">Welcome to Messages</h3>
          <p className="text-gray-600 mb-4">Select a conversation from the sidebar to start messaging, or create a new one to get started.</p>
          <div className="text-sm text-gray-500">
            <p>💬 Real-time messaging</p>
            <p>👥 Group conversations</p>
            <p>🔒 Secure and private</p>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col h-full">
      {/* Header */}
      <div className="bg-white border-b px-6 py-4 shadow-sm">
        <div className="flex items-center space-x-3">
          <div className="w-10 h-10 bg-gradient-to-br from-indigo-400 to-purple-500 rounded-full flex items-center justify-center text-white font-bold">
            {(selectedConversation.name || 'DM').charAt(0).toUpperCase()}
          </div>
          <div>
            <h2 className="text-lg font-semibold text-gray-900">
              {selectedConversation.name || 'Direct Message'}
            </h2>
            <p className="text-sm text-gray-500">
              {selectedConversation.participants?.length || 0} participants
            </p>
          </div>
        </div>
      </div>

      {/* Messages */}
      <div className="flex-1 overflow-y-auto p-4 space-y-4 bg-gray-50">
        {loading ? (
          <div className="flex justify-center items-center h-full">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-indigo-600"></div>
          </div>
        ) : messages.length === 0 ? (
          <div className="text-center text-gray-500 mt-12">
            <p className="text-lg font-medium mb-2">No messages yet</p>
            <p>Be the first to send a message in this conversation!</p>
          </div>
        ) : (
          messages.map((message, index) => {
            const showDate = index === 0 || 
              formatDate(message.created_at) !== formatDate(messages[index - 1].created_at);
            
            return (
              <div key={message.id}>
                {showDate && (
                  <div className="text-center my-4">
                    <span className="bg-white px-4 py-1 rounded-full text-xs text-gray-500 shadow-sm">
                      {formatDate(message.created_at)}
                    </span>
                  </div>
                )}
                <div
                  className={`flex ${message.sender_id === currentUser.id ? 'justify-end' : 'justify-start'} message-slide-in`}
                >
                  <div
                    className={`max-w-xs lg:max-w-md px-4 py-2 rounded-2xl shadow-sm ${message.sender_id === currentUser.id ? 'bg-indigo-600 text-white rounded-br-sm' : 'bg-white text-gray-900 rounded-bl-sm border'}`}
                  >
                    {message.sender_id !== currentUser.id && (
                      <p className="text-xs font-medium text-gray-500 mb-1">
                        {message.sender?.display_name || message.sender?.username}
                      </p>
                    )}
                    <p className="text-sm break-words">{message.content}</p>
                    <p className={`text-xs mt-1 ${message.sender_id === currentUser.id ? 'text-indigo-200' : 'text-gray-400'}`}>
                      {formatTime(message.created_at)}
                    </p>
                  </div>
                </div>
              </div>
            );
          })
        )}
        <div ref={messagesEndRef} />
      </div>

      {/* Message Input */}
      <form onSubmit={handleSendMessage} className="bg-white border-t p-4">
        <div className="flex space-x-4 items-end">
          <div className="flex-1">
            <input
              ref={inputRef}
              type="text"
              value={newMessage}
              onChange={(e) => setNewMessage(e.target.value)}
              placeholder="Type a message..."
              className="w-full border border-gray-300 rounded-2xl px-4 py-2 focus:ring-2 focus:ring-indigo-500 focus:border-transparent resize-none"
              disabled={loading}
              maxLength={1000}
            />
          </div>
          <button
            type="submit"
            disabled={loading || !newMessage.trim()}
            className="bg-indigo-600 text-white p-2 rounded-full hover:bg-indigo-700 disabled:opacity-50 disabled:cursor-not-allowed transition duration-200 flex-shrink-0"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 19l9 2-9-18-9 18 9-2zm0 0v-8" />
            </svg>
          </button>
        </div>
        {newMessage.length > 900 && (
          <p className="text-xs text-gray-500 mt-1">
            {1000 - newMessage.length} characters remaining
          </p>
        )}
      </form>
    </div>
  );
}
