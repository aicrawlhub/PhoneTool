package com.phone.phonetool;

import java.net.DatagramPacket;
import java.net.DatagramSocket;
import java.net.InetAddress;

public class UdpScanner {
    public interface DiscoveryCallback {
        void onDiscovered(String ip, int port);
    }

    public static void listenForPC(final DiscoveryCallback callback) {
        new Thread(new Runnable() {
            @Override
            public void run() {
                try {
                    DatagramSocket socket = new DatagramSocket(8766);
                    byte[] buffer = new byte[1024];
                    DatagramPacket packet = new DatagramPacket(buffer, buffer.length);
                    while (true) {
                        socket.receive(packet);
                        String msg = new String(packet.getData(), 0, packet.getLength());
                        if (msg.startsWith("PHONETOOL_SERVER")) {
                            InetAddress address = packet.getAddress();
                            callback.onDiscovered(address.getHostAddress(), 8765);
                            break;
                        }
                    }
                    socket.close();
                } catch (Exception e) {
                    e.printStackTrace();
                }
            }
        }).start();
    }
}
