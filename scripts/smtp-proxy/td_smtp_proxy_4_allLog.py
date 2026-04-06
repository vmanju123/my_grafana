import socket
import argparse
import logging
import threading
import hmac
import hashlib
import base64
import sys
import getpass
import time
from concurrent.futures import ThreadPoolExecutor

#  pyinstaller --onefile td_smtp_proxy.py

# ===================== CONFIGURATIONS =====================
DEFAULT_PROXY_ADDR = '127.0.0.1'
DEFAULT_PROXY_PORT = 2525
DEFAULT_SMTP_SERVER = '127.0.0.1'
DEFAULT_SMTP_PORT = 25
DEFAULT_TIMEOUT = 300  # seconds
BUFFER_SIZE = 65536

# ===================== LOGGING =====================
# logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
# logger = logging.getLogger()

# shutdown_event = threading.Event()

# ===================== LOGGING =====================
import sys
import time
import logging

class RealTimeFormatter(logging.Formatter):
    """Custom formatter to ensure real-time millisecond timestamps."""
    converter = time.localtime

    def formatTime(self, record, datefmt=None):
        ct = self.converter(record.created)
        t = time.strftime("%Y-%m-%d %H:%M:%S", ct)
        return f"{t}.{int(record.msecs):03d}"

# Setup console handler with real-time flush
formatter = RealTimeFormatter("%(asctime)s - %(levelname)s - %(message)s")

console_handler = logging.StreamHandler(sys.stdout)
console_handler.setFormatter(formatter)

logger = logging.getLogger()
logger.setLevel(logging.INFO)
logger.handlers.clear()
logger.addHandler(console_handler)

# Force stdout to flush line-by-line (real-time in PyInstaller too)
if hasattr(sys.stdout, "reconfigure"):
    sys.stdout.reconfigure(line_buffering=True)
else:
    sys.stdout.flush()

shutdown_event = threading.Event()


# ===================== AUTH HELPERS =====================
def generate_cram_md5_challenge():
    """Generate a random CRAM-MD5 challenge."""
    challenge = base64.b64encode(f"<{int(time.time())}.random-challenge@localhost>".encode()).decode()
    return challenge

def verify_cram_md5_response(challenge, response, username, password):
    """Verify the CRAM-MD5 response from the client."""
    try:
        decoded_challenge = base64.b64decode(challenge)
        expected_hmac = hmac.new(password.encode(), decoded_challenge, hashlib.md5).hexdigest()
        expected_response = f"{username} {expected_hmac}"
        return response == base64.b64encode(expected_response.encode()).decode()
    except Exception as e:
        logger.error(f"CRAM-MD5 verification failed: {e}")
        return False
# ===================== MAIN HANDLERS =====================

# ===================== MAIN HANDLERS =====================
def handle_client(client_socket, client_address, smtp_server, smtp_port, timeout_duration, username=None, password=None):
    """Handle communication between client and SMTP server."""
    client_ip, client_port = client_address
    connection_start = time.time()
    
    def elapsed():
        return f"{(time.time() - start_time):.3f}s"

    logger.info(f"Accepted connection from {client_ip}:{client_port}")

    start_time = connection_start
    close_reason = "Unknown"
    closer = "Unknown"
    

    try:
        # --- Create and configure sockets ---
        smtp_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        smtp_socket.settimeout(timeout_duration)
        client_socket.settimeout(timeout_duration)

        # --- Connect to SMTP server ---
        try:
            smtp_socket.connect((smtp_server, smtp_port))
            smtp_server_ip = smtp_socket.getpeername()[0]  # ✅ moved AFTER connect()
            logger.info(f"[CONNECT] Connected to SMTP server {smtp_server_ip}:{smtp_port}, client:{client_ip}:{client_port}")
        except socket.timeout:
            logger.error(f"[TIMEOUT] Connection to SMTP server {smtp_server}:{smtp_port} timed out. client:{client_ip}:{client_port}")
            client_socket.close()
            return
        except Exception as e:
            logger.error(f"[ERROR] Failed to connect to SMTP server {smtp_server}:{smtp_port}: {e}, client:{client_ip}:{client_port}")
            client_socket.close()
            return

        # ========== INITIAL SERVER ACK ==========
        try:
            initial_ack = smtp_socket.recv(BUFFER_SIZE)
            if initial_ack:
                msg = initial_ack.decode(errors="ignore").strip()
                logger.info(f"[ACK][INITIAL] SMTP server ({smtp_server_ip}) → Proxy: {msg}, client:{client_ip}:{client_port}")
                client_socket.sendall(initial_ack)
            else:
                logger.warning(f"[WARN] SMTP server ({smtp_server_ip}) did not send an initial ACK., client:{client_ip}:{client_port}")
        except socket.timeout:
            logger.error(f"[TIMEOUT] SMTP server ({smtp_server_ip}) failed to send initial ACK within {timeout_duration}s, client:{client_ip}:{client_port}")
            try:
                client_socket.sendall(b"421 SMTP server did not respond in time\r\n")
            except Exception:
                pass
            client_socket.close()
            smtp_socket.close()
            return
        except Exception as e:
            logger.error(f"[ERROR] Reading initial ACK from {smtp_server_ip} failed: {e}")
            client_socket.close()
            smtp_socket.close()
            return
        # ========================================================

        # --- Continuous communication loop ---
        smtp_socket.settimeout(timeout_duration)
        client_socket.settimeout(timeout_duration)

        done = threading.Event()

        def forward_client():
            """Forward client → proxy → server with logging."""
            last_data_time = time.time()
            try:
                while not done.is_set():
                    try:
                        data = client_socket.recv(BUFFER_SIZE)
                        if not data:
                            logger.info(f"[CLOSE] Client {client_ip}:{client_port} closed connection first.")
                            return "Client"

                        last_data_time = time.time()
                        # msg = data.decode(errors="ignore").strip()
                        # short_msg = (msg[:25] + "...") if len(msg) > 10 else msg
                        # logger.info(f"[REQ] Client {client_ip}:{client_port} → Proxy → SMTP({smtp_server_ip}) short_msg:{short_msg}")
                        # logger.info(f"[REQ] Client {client_ip}:{client_port} → Proxy → SMTP({smtp_server_ip})")
                        logger.info(f"[{elapsed()}][REQ] Client {client_ip}:{client_port} → Proxy → SMTP({smtp_server_ip})")


                        smtp_socket.sendall(data)

                        if b'QUIT' in data.upper():
                            logger.info(f"[{elapsed()}][QUIT] Client {client_ip}:{client_port} requested QUIT.")
                            return "Client (QUIT)"

                    except socket.timeout:
                        if time.time() - last_data_time >= timeout_duration:
                            logger.warning(f"[TIMEOUT] No data from Client ↔ Proxy for {timeout_duration}s (Client: {client_ip}:{client_port}, SMTP: {smtp_server_ip})")
                            try:
                                client_socket.sendall(b"421 Timeout - closing connection\r\n")
                            except Exception:
                                pass
                            return "Client Timeout"
                        continue
                    except socket.error as e:
                        logger.error(f"[ERROR] Client→Proxy→Server ({client_ip}:{client_port}→{smtp_server_ip}) socket error: {e}")
                        return "Client Socket Error"
            finally:
                done.set()

        def forward_server():
            """Forward server → proxy → client with logging."""
            last_data_time = time.time()
            try:
                while not done.is_set():
                    try:
                        data = smtp_socket.recv(BUFFER_SIZE)
                        if not data:
                            logger.info(f"[CLOSE] SMTP server ({smtp_server_ip}) closed connection first for Client {client_ip}:{client_port}")
                            return "SMTP Server"

                        last_data_time = time.time()
                        msg = data.decode(errors="ignore").strip()
                        short_msg = (msg[:10] + "...") if len(msg) > 10 else msg
                        # logger.info(f"[ACK] SMTP({smtp_server_ip}) → Proxy → Client {client_ip}:{client_port} short_msg:{short_msg}")
                        logger.info(f"[{elapsed()}][ACK] SMTP({smtp_server_ip}) → Proxy → Client {client_ip}:{client_port} short_msg:{short_msg}")
                        client_socket.sendall(data)

                    except socket.timeout:
                        if time.time() - last_data_time >= timeout_duration:
                            logger.warning(f"[TIMEOUT] No data from SMTP Server ↔ Proxy for {timeout_duration}s (Client: {client_ip}:{client_port} , SMTP: {smtp_server_ip})")
                            try:
                                client_socket.sendall(b"421 Timeout - closing connection\r\n")
                            except Exception:
                                pass
                            return "SMTP Timeout"
                        continue
                    except socket.error as e:
                        logger.error(f"[ERROR] Server→Proxy→Client ({smtp_server_ip}→{client_ip}:{client_port}) socket error: {e}")
                        return "SMTP Socket Error"
            finally:
                done.set()

        # --- Run both directions concurrently ---
        with ThreadPoolExecutor(max_workers=2) as pool:
            future_client = pool.submit(forward_client)
            future_server = pool.submit(forward_server)
            done.wait()

            # --- Determine who closed first ---
            try:
                closer = future_client.result() or future_server.result() or "Unknown"
            except Exception:
                closer = "Unknown"

    except socket.error as e:
        logger.error(f"[ERROR] Failed to establish SMTP server connection for client {client_ip}:{client_port}: {e}")
        try:
            client_socket.sendall(b"421 Unable to connect to upstream SMTP server\r\n")
        except Exception:
            pass
        client_socket.close()
        return

    # --- Cleanup ---
    for s in (smtp_socket, client_socket):
        try:
            s.shutdown(socket.SHUT_RDWR)
        except Exception:
            pass
        try:
            s.close()
        except Exception:
            pass

    duration = round(time.time() - start_time, 2)
    # logger.info(f"[CLOSE] Connection closed (initiated by {closer}). Client: {client_ip}:{client_port}, SMTP: {smtp_server_ip}, Duration: {duration}s")
    logger.info(f"[{elapsed()}][CLOSE] Connection closed by {closer}. Client: {client_ip}:{client_port}, SMTP: {smtp_server_ip}, Total: {duration}s")
# minimal log handle_client()
# def handle_client(client_socket, client_address, smtp_server, smtp_port, timeout_duration, username=None, password=None):
#     """Handle communication between client and SMTP server."""
#     client_ip, client_port = client_address
#     logger.info(f"Accepted connection from {client_ip}:{client_port}")

#     start_time = time.time()
#     close_reason = "Unknown"
#     closer = "Unknown"

#     try:
#         # --- Create and configure sockets ---
#         smtp_socket = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
#         smtp_socket.settimeout(timeout_duration)
#         client_socket.settimeout(timeout_duration)

#         # --- Connect to SMTP server ---
#         try:
#             smtp_socket.connect((smtp_server, smtp_port))
#             smtp_server_ip = smtp_socket.getpeername()[0]  # ✅ moved AFTER connect()
#             logger.info(f"[CONNECT] Connected to SMTP server {smtp_server_ip}:{smtp_port}")
#         except socket.timeout:
#             logger.error(f"[TIMEOUT] Connection to SMTP server {smtp_server}:{smtp_port} timed out.")
#             client_socket.close()
#             return
#         except Exception as e:
#             logger.error(f"[ERROR] Failed to connect to SMTP server {smtp_server}:{smtp_port}: {e}")
#             client_socket.close()
#             return

#         # ========== NEW LOGIC: Check initial server ACK ==========
#         try:
#             initial_ack = smtp_socket.recv(BUFFER_SIZE)
#             if initial_ack:
#                 msg = initial_ack.decode(errors="ignore").strip()
#                 logger.info(f"[ACK] SMTP server ({smtp_server_ip}) initial response: {msg}")
#                 client_socket.sendall(initial_ack)
#             else:
#                 logger.warning(f"[WARN] SMTP server ({smtp_server_ip}) did not send an initial ACK.")
#         except socket.timeout:
#             logger.error(f"[TIMEOUT] SMTP server ({smtp_server_ip}) failed to send initial ACK within {timeout_duration}s")
#             try:
#                 client_socket.sendall(b"421 SMTP server did not respond in time\r\n")
#             except Exception:
#                 pass
#             client_socket.close()
#             smtp_socket.close()
#             return
#         except Exception as e:
#             logger.error(f"[ERROR] Reading initial ACK from {smtp_server_ip} failed: {e}")
#             client_socket.close()
#             smtp_socket.close()
#             return
#         # ========================================================

#     except socket.error as e:
#         logger.error(f"[ERROR] Failed to establish SMTP server connection for client {client_ip}: {e}")
#         try:
#             client_socket.sendall(b"421 Unable to connect to upstream SMTP server\r\n")
#         except Exception:
#             pass
#         client_socket.close()
#         return

#     # --- Proxy data between client and server ---
#     done = threading.Event()

#     with ThreadPoolExecutor(max_workers=2) as pool:
#         future_client = pool.submit(
#             forward_client_to_server, client_socket, smtp_socket, done,
#             client_address, smtp_server_ip, timeout_duration, username, password
#         )
#         future_server = pool.submit(
#             forward_server_to_client, smtp_socket, client_socket, done,
#             client_address, smtp_server_ip, timeout_duration
#         )

#     done.wait()

#     # --- Determine who closed first ---
#     try:
#         closer = future_client.result() or future_server.result() or "Unknown"
#     except Exception:
#         pass

#     close_reason = f"Connection closed (initiated by {closer})"

#     # --- Cleanup ---
#     for s in (smtp_socket, client_socket):
#         try:
#             s.shutdown(socket.SHUT_RDWR)
#         except Exception:
#             pass
#         try:
#             s.close()
#         except Exception:
#             pass

#     duration = round(time.time() - start_time, 2)
#     logger.info(f"{close_reason}. Client: {client_ip}, SMTP: {smtp_server_ip}, Duration: {duration}s")


def forward_client_to_server(client_socket, smtp_socket, done_event, client_address, smtp_server_ip,
                             timeout_duration, username, password):
    """Forward data from client to SMTP server."""
    client_ip, _ = client_address
    last_data_time = time.time()
    try:
        while not done_event.is_set():
            try:
                data = client_socket.recv(BUFFER_SIZE)
                if not data:
                    logger.info(f"Client {client_ip} closed connection first.")
                    return "Client"
                last_data_time = time.time()

                # Handle AUTH CRAM-MD5
                if b'AUTH CRAM-MD5' in data.upper():
                    challenge = generate_cram_md5_challenge()
                    client_socket.sendall(b"334 " + challenge.encode() + b"\r\n")

                    try:
                        resp = client_socket.recv(BUFFER_SIZE).strip().decode()
                        if not resp:
                            return "Client"
                    except socket.timeout:
                        logger.warning(f"TIMEOUT: No CRAM-MD5 response from Client {client_ip} in {timeout_duration}s")
                        try:
                            client_socket.sendall(b"421 Timeout - closing connection\r\n")
                        except Exception:
                            pass
                        return "Client Timeout"

                    if username and password and verify_cram_md5_response(challenge, resp, username, password):
                        client_socket.sendall(b"235 Authentication successful\r\n")
                    else:
                        client_socket.sendall(b"535 Authentication failed\r\n")
                        return "Client (Auth Failed)"
                else:
                    smtp_socket.sendall(data)

                    if b'QUIT' in data.upper():
                        logger.info(f"QUIT command received from Client {client_ip}")
                        return "Client (QUIT)"

            except socket.timeout:
                if time.time() - last_data_time >= timeout_duration:
                    logger.warning(f"TIMEOUT: No data from Client ↔ Proxy for {timeout_duration}s (Client: {client_ip}, SMTP: {smtp_server_ip})")
                    try:
                        client_socket.sendall(b"421 Timeout - closing connection\r\n")
                    except Exception:
                        pass
                    return "Client Timeout"
                continue

            except socket.error as e:
                logger.error(f"Socket error (Client→Proxy→Server) from {client_ip} to {smtp_server_ip}: {e}")
                return "Client Socket Error"

    finally:
        done_event.set()


def forward_server_to_client(smtp_socket, client_socket, done_event, client_address, smtp_server_ip, timeout_duration):
    """Forward data from SMTP server to client."""
    client_ip, _ = client_address
    last_data_time = time.time()
    try:
        while not done_event.is_set():
            try:
                data = smtp_socket.recv(BUFFER_SIZE)
                if not data:
                    logger.info(f"SMTP server ({smtp_server_ip}) closed connection first for Client {client_ip}")
                    return "SMTP Server"
                last_data_time = time.time()
                client_socket.sendall(data)
            except socket.timeout:
                if time.time() - last_data_time >= timeout_duration:
                    logger.warning(f"TIMEOUT: No data from SMTP Server ↔ Proxy for {timeout_duration}s (Client: {client_ip}, SMTP: {smtp_server_ip})")
                    try:
                        client_socket.sendall(b"421 Timeout - closing connection\r\n")
                    except Exception:
                        pass
                    return "SMTP Timeout"
                continue
            except socket.error as e:
                logger.error(f"Socket error (Server→Proxy→Client) for Client {client_ip}, SMTP {smtp_server_ip}: {e}")
                return "SMTP Socket Error"
    finally:
        done_event.set()


# ===================== VALIDATION & SHUTDOWN =====================
def validate_args(args, username, password):
    if not (1 <= args.proxy_port <= 65535):
        raise ValueError("Proxy port must be between 1 and 65535")
    if not (1 <= args.smtp_port <= 65535):
        raise ValueError("SMTP port must be between 1 and 65535")
    if args.timeout_duration <= 0:
        raise ValueError("Timeout duration must be positive")
    if args.encryption and (not username or not password):
        raise ValueError("Username/password required when encryption is enabled")
    return True


def shutdown_handler(signum=None, frame=None):
    logger.info("Graceful shutdown initiated...")
    shutdown_event.set()


# ===================== MAIN PROXY =====================
def start_proxy(proxy_addr, proxy_port, smtp_server, smtp_port, timeout_duration, username=None, password=None):
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server_socket:
        server_socket.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        server_socket.bind((proxy_addr, proxy_port))
        server_socket.listen(5)
        server_socket.settimeout(1.0)
        logger.info(f"SMTP Proxy listening on {proxy_addr}:{proxy_port}")

        with ThreadPoolExecutor() as pool:
            while not shutdown_event.is_set():
                try:
                    client_socket, client_address = server_socket.accept()
                    pool.submit(handle_client, client_socket, client_address, smtp_server, smtp_port,
                                timeout_duration, username, password)
                except socket.timeout:
                    continue
                except Exception as e:
                    if shutdown_event.is_set():
                        break
                    logger.error(f"Accept error: {e}")

    logger.info("SMTP Proxy has shut down.")


# ===================== ENTRY POINT =====================
if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Secure SMTP Proxy with Close-Origin Logging")
    parser.add_argument("--proxy_addr", type=str, default=DEFAULT_PROXY_ADDR)
    parser.add_argument("--proxy_port", type=int, default=DEFAULT_PROXY_PORT)
    parser.add_argument("--smtp_server", type=str, default=DEFAULT_SMTP_SERVER)
    parser.add_argument("--smtp_port", type=int, default=DEFAULT_SMTP_PORT)
    parser.add_argument("--timeout_duration", type=int, default=DEFAULT_TIMEOUT)
    parser.add_argument("--encryption", action='store_true', help="Enable CRAM-MD5 Authentication")

    args = parser.parse_args()

    username, password = None, None
    if args.encryption:
        username = input("Enter SMTP username: ")
        password = getpass.getpass("Enter SMTP password: ")

    try:
        if validate_args(args, username, password):
            logger.info("Starting SMTP Proxy...")
            start_proxy(args.proxy_addr, args.proxy_port, args.smtp_server, args.smtp_port,
                        args.timeout_duration, username, password)
    except KeyboardInterrupt:
        shutdown_handler()
    except Exception as e:
        logger.error(f"Unexpected error: {e}")
    finally:
        logger.info("SMTP Proxy stopped.")
        sys.exit(0)
