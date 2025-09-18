import { useEffect, useRef, useState } from 'react';

const WS_URL = process.env.NEXT_PUBLIC_WS_URL || 'ws://localhost:8080';

export const useSocket = () => {
  const [socket, setSocket] = useState(null);
  const [connected, setConnected] = useState(false);
  const reconnectAttempts = useRef(0);
  const maxReconnectAttempts = 5;

  useEffect(() => {
    const token = typeof window !== 'undefined' ? localStorage.getItem('token') : null;
    if (!token) return;

    const connectWebSocket = () => {
      const newSocket = new WebSocket(`${WS_URL}/ws?token=${token}`);
      
      newSocket.onopen = () => {
        setConnected(true);
        setSocket(newSocket);
        reconnectAttempts.current = 0;
      };

      newSocket.onclose = () => {
        setConnected(false);
        setSocket(null);

        // Attempt reconnection
        if (reconnectAttempts.current < maxReconnectAttempts) {
          reconnectAttempts.current++;
          setTimeout(connectWebSocket, 3000);
        }
      };

      newSocket.onerror = () => {
        // handled by onclose
      };

      return newSocket;
    };

    const ws = connectWebSocket();

    return () => {
      if (ws) {
        ws.close();
      }
    };
  }, []);

  const sendMessage = (message) => {
    if (socket && connected) {
      socket.send(JSON.stringify(message));
    }
  };

  return { socket, connected, sendMessage };
};
