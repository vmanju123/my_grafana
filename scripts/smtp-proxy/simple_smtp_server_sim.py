import socketserver
import socket
import threading
import time

HOST, PORT = "localhost", 2527

# A threading mix-in to handle multiple clients at once
class ThreadingTCPServer(socketserver.ThreadingMixIn, socketserver.TCPServer):
    pass

class SMTPEchoHandler(socketserver.BaseRequestHandler):
    """
    A simple handler that mimics an SMTP server and enforces a timeout.
    """
    def handle(self):
        # Get the client's address for logging
        client_address = self.client_address[0]
        print(f"Connection from: {client_address}")
        # This is the key part: set a 5-second timeout on the connection socket.
        # If no data is received in 5 seconds, a socket.timeout exception is raised.
        # self.request.settimeout(10.0)

        try:
            # time.sleep(25)
            # 1. Send the SMTP welcome message
            self.request.sendall(b"220 localhost ESMTP server ready\r\n")
            # time.sleep(25)
            # 2. Loop to receive commands from the client
            while True:
                
                # Wait for data. If it times out, the except block will catch it.
                data = self.request.recv(1024).strip()
                
                # If the client disconnects, data will be empty
                if not data:
                    print(f"Client {client_address} disconnected.")
                    break
                
                command = data.decode('utf-8').upper()
                print(f"Received from {client_address}: {command}")

                # 3. Respond to basic SMTP commands
                if command.startswith("HELO") or command.startswith("EHLO"):
                    self.request.sendall(b"250 Hello\r\n")
                elif command.startswith("MAIL FROM"):
                    self.request.sendall(b"250 OK\r\n")
                elif command.startswith("RCPT TO"):
                    self.request.sendall(b"250 OK\r\n")
                elif command.startswith("DATA"):
                    self.request.sendall(b"354 End data with <CR><LF>.<CR><LF>\r\n")
                    # In a real server, you'd receive the email body here.
                elif command.startswith("QUIT"):
                    self.request.sendall(b"221 Bye\r\n")
                    break
                else:
                    # Acknowledge any other command, including the end-of-data marker '.'
                    self.request.sendall(b"250 OK\r\n")
                    
        except socket.timeout:
            print(f"Connection from {client_address} timed out after 5 seconds.")
            self.request.sendall(b"421 4.4.2 Timeout. Closing connection.\r\n")
        except Exception as e:
            print(f"An error occurred with {client_address}: {e}")
        finally:
            print(f"Closing connection for {client_address}.")


if __name__ == "__main__":
    print(f"Starting dummy SMTP server on {HOST}:{PORT}...")
    # Use the threading server to handle multiple simultaneous connections
    server = ThreadingTCPServer((HOST, PORT), SMTPEchoHandler)

    try:
        # Start the server and keep it running until you press Ctrl+C
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nServer is shutting down.")
        server.shutdown()
        server.server_close()
        
# import asyncio
# from aiosmtpd.controller import Controller

# # This handler class defines what to do when an email is received.
# # For this example, we'll just print the email's details.
# class CustomHandler:
#     async def handle_DATA(self, server, session, envelope):
#         """
#         This method is called when the server receives the email data.
#         """
#         print("--- New Message Received ---")
#         print(f"From: {envelope.mail_from}")
#         print(f"To: {', '.join(envelope.rcpt_tos)}")
#         # Decode the email content from bytes to a string
#         message_data = envelope.content.decode('utf8', errors='replace')
#         print(f"--- Message Content ---\n{message_data}")
#         print("--- End of Message ---\n")
        
#         # Return '250 OK' to tell the client the message was accepted.
#         return '250 Message accepted for delivery'

# async def run_server():
#     """
#     Initializes and runs the SMTP server.
#     """
#     handler = CustomHandler()
    
#     # The Controller manages the server's lifecycle.
#     controller = Controller(
#         handler,
#         hostname='localhost',  # Listen only on the local machine
#         port=2527,             # The custom port to listen on
#         server_kwargs={
#             # This is the key argument for the timeout.
#             # It specifies the time in seconds to wait for a command.
#             'command_timeout': 5.0,
#         }
#     )

#     print(f"SMTP server starting on localhost:2527...")
#     print("Server will disconnect clients after 5 seconds of inactivity.")
    
#     # Start the server and run it forever
#     controller.start()
    
#     try:
#         # Keep the server running until you stop it (e.g., with Ctrl+C)
#         while True:
#             await asyncio.sleep(1)
#     except KeyboardInterrupt:
#         print("Shutting down the server.")
#     finally:
#         # Properly stop the server
#         controller.stop()

# if __name__ == '__main__':
#     # Run the asynchronous server
#     asyncio.run(run_server())
    
    
    
# import socket
# import time

# sudo python3 simple_smtp_server.py
# telnet 127.0.0.1 25
# 220 Simple SMTP Test Server Ready
# HELO test
# 250 OK
# QUIT
# 221 Bye


# HOST = "0.0.0.0"  # Listen on all interfaces
# PORT = 2527      # SMTP port (requires root/admin privileges on Linux)

# def handle_client(conn, addr):
#     print(f"Connection from {addr}")
#     # Send initial 220 greeting
#     conn.sendall(b"220 Simple SMTP Test Server Ready\r\n")

#     while True:
#         data = conn.recv(1024)
#         if not data:
#             break
#         print(f"Client: {data.decode(errors='ignore').strip()}")
        
#         # Simulate slow server (for proxy testing)
#         time.sleep(5)

#         # Respond with a generic 250 OK for every command
#         conn.sendall(b"250 OK\r\n")

#         # If client sends QUIT, respond and close
#         if data.upper().startswith(b"QUIT"):
#             conn.sendall(b"221 Bye\r\n")
#             break

#     conn.close()
#     print(f"Connection closed: {addr}")

# def main():
#     print(f"Starting simple SMTP server on port {PORT}...")
#     with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server:
#         server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
#         server.bind((HOST, PORT))
#         server.listen(5)
#         print("Server listening...")

#         while True:
#             conn, addr = server.accept()
#             handle_client(conn, addr)

# if __name__ == "__main__":
#     main()


# TIMEOUT 
# import socket
# import time

# HOST = "0.0.0.0"
# PORT = 25  # Use 2525 if you don’t want root privileges

# def handle_client(conn, addr):
#     print(f"Connection from {addr}")
#     conn.sendall(b"220 Simple SMTP Timeout Test Server Ready\r\n")

#     while True:
#         data = conn.recv(1024)
#         if not data:
#             break

#         cmd = data.decode(errors='ignore').strip()
#         print(f"Client: {cmd}")

#         # Simulate delay (timeout)
#         time.sleep(5)
#         # conn.sendall(b"250 OK\r\n")

#         # Respond with timeout-style message
#         response = b"421 4.4.2 Connection timed out. Goodbye.\r\n"
#         conn.sendall(response)

#         # Always close after timeout simulation
#         break

#     conn.close()
#     print(f"Connection closed: {addr}")

# def main():
#     print(f"Starting SMTP Timeout Test Server on port {PORT}...")
#     with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server:
#         server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
#         server.bind((HOST, PORT))
#         server.listen(5)
#         print("Server listening...")

#         while True:
#             conn, addr = server.accept()
#             handle_client(conn, addr)

# if __name__ == "__main__":
#     main()
