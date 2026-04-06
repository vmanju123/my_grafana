import socket
import argparse
import logging
import threading
# import signal
# import time
from concurrent.futures import ThreadPoolExecutor
import hmac
import hashlib
import base64
import sys
import getpass

# pyinstaller --onefile td_smtp_proxy.py

# Configurations and Defaults
DEFAULT_PROXY_ADDR = '127.0.0.1'
DEFAULT_PROXY_PORT = 2525
DEFAULT_SMTP_SERVER = '127.0.0.1'
DEFAULT_SMTP_PORT = 25
DEFAULT_TIMEOUT = 300  # in seconds (5 minutes)
# MAX_CONNECTIONS = 2  # Maximum concurrent connections to avoid resource exhaustion
BUFFER_SIZE = 65536  # Buffer size for socket read/write

# Set up logging
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger()

# Global variable to manage shutdown signal
shutdown_event = threading.Event()

def generate_cram_md5_challenge():
    """Generate a random CRAM-MD5 challenge."""
    challenge = base64.b64encode(b"<1234567890.random-challenge>").decode()  # Placeholder
    return challenge

def verify_cram_md5_response(challenge, response, username, password):
    """Verify the CRAM-MD5 response from the client."""
    decoded_challenge = base64.b64decode(challenge)
    expected_response = hmac.new(password.encode(), decoded_challenge, hashlib.md5).hexdigest()
    expected_response = f"{username} {expected_response}"
    return response == base64.b64encode(expected_response.encode()).decode()

def handle_client(client_socket, client_address, smtp_server, smtp_port, timeout_duration, username=None, password=None):
    """Handle communication between client and SMTP server with secure error handling."""
    logger.info(f"Accepted connection from {client_address}")

    try:
        # Connect to the actual SMTP server
        smtp_socket = socket.create_connection((smtp_server, smtp_port))
        smtp_socket.settimeout(timeout_duration)
    except socket.error as e:
        logger.error(f"Failed to connect to SMTP server: {e}")
        client_socket.close()
        return

    client_socket.settimeout(timeout_duration)
    done = threading.Event()

    # Handle bidirectional communication using threads
    with ThreadPoolExecutor(max_workers=2) as pool:
        pool.submit(handle_auth, client_socket, smtp_socket, done, username, password)
        pool.submit(copy_and_close, smtp_socket, client_socket, done, timeout_duration)

    done.wait()

    smtp_socket.close()
    client_socket.close()
    logger.info(f"Closed connection from {client_address}")

def handle_auth(client_socket, smtp_socket, done_event, username=None, password=None):
    """Handle CRAM-MD5 authentication if required by the client."""
    try:
        while True:
            data = client_socket.recv(BUFFER_SIZE)
            if not data:
                break

            # Handle CRAM-MD5 Authentication Request
            if b'AUTH CRAM-MD5' in data:
                # Generate challenge
                challenge = generate_cram_md5_challenge()
                client_socket.sendall(b"334 " + challenge.encode() + b"\r\n")
                
                # Get response from the client
                client_response = client_socket.recv(BUFFER_SIZE).strip().decode()

                # Ensure username and password are provided for CRAM-MD5 authentication
                if username and password:
                    # Verify the response
                    if verify_cram_md5_response(challenge, client_response, username, password):
                        client_socket.sendall(b"235 Authentication successful\r\n")
                    else:
                        client_socket.sendall(b"535 Authentication failed\r\n")
                        break
                else:
                    client_socket.sendall(b"535 Authentication failed: Missing credentials\r\n")
                    break
            else:
                # Forward other data normally
                smtp_socket.sendall(data)
                
    except socket.timeout:
        logger.warning("Connection timed out during authentication.")
    except socket.error as e:
        logger.error(f"Socket error during authentication: {e}")
    finally:
        done_event.set()

def copy_and_close(src_socket, dst_socket, done_event, timeout_duration):
    """Copy data from src_socket to dst_socket and handle clean close."""
    try:
        while True:
            data = src_socket.recv(BUFFER_SIZE)
            if not data:
                break
            if b'QUIT' in data:
                logger.info("QUIT command received, closing connections")
                break
            dst_socket.sendall(data)
    except socket.timeout:
        logger.warning("Connection timed out")
    except socket.error as e:
        logger.error(f"Socket error during communication: {e}")
    finally:
        src_socket.close()
        dst_socket.close()
        done_event.set()

def validate_args(args, username, password):
    """Validate command-line arguments for security and correctness."""
    if not (1 <= args.proxy_port <= 65535):
        raise ValueError("Proxy port must be between 1 and 65535")
    if not (1 <= args.smtp_port <= 65535):
        raise ValueError("SMTP port must be between 1 and 65535")
    if args.timeout_duration <= 0:
        raise ValueError("Timeout duration must be a positive integer")
    if args.encryption and (not username or not password):
        raise ValueError("Username and password are required if encryption is enabled.")
    return True

def shutdown_handler(signum, frame):
    """Signal handler to gracefully shutdown the proxy."""
    logger.info(f"Received signal {signum}. Initiating graceful shutdown...")
    shutdown_event.set()

def start_proxy(proxy_addr, proxy_port, smtp_server, smtp_port, timeout_duration, username=None, password=None):
    """Start the secure, production-ready SMTP proxy."""
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server_socket:
        server_socket.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        server_socket.bind((proxy_addr, proxy_port))
        server_socket.listen(5)
        logger.info(f"SMTP Proxy listening on {proxy_addr}:{proxy_port}")

        # Limit concurrent connections using a thread pool
        with ThreadPoolExecutor() as pool: #MAX_CONNECTIONS
            while not shutdown_event.is_set():
                try:
                    client_socket, client_address = server_socket.accept()
                    pool.submit(handle_client, client_socket, client_address, smtp_server, smtp_port, timeout_duration, username, password)
                except socket.timeout:
                    # Handle case where shutdown happens between socket operations
                    if shutdown_event.is_set():
                        break
                except socket.error as e:
                    if shutdown_event.is_set():
                        break  # Stop accepting new connections during shutdown
                    logger.error(f"Error accepting connection: {e}")

    logger.info("SMTP Proxy has shut down.")

if __name__ == "__main__":
    # Argument parser for command-line input with -h/--help
    parser = argparse.ArgumentParser(description="Secure, Efficient SMTP Proxy")

    parser.add_argument("--proxy_addr", type=str, default=DEFAULT_PROXY_ADDR,
                        help=f"Address to listen for incoming SMTP connections (default: {DEFAULT_PROXY_ADDR})")
    parser.add_argument("--proxy_port", type=int, default=DEFAULT_PROXY_PORT,
                        help=f"Port to listen for incoming SMTP connections (default: {DEFAULT_PROXY_PORT})")
    parser.add_argument("--smtp_server", type=str, default=DEFAULT_SMTP_SERVER,
                        help=f"Address of the real SMTP server to forward to (default: {DEFAULT_SMTP_SERVER})")
    parser.add_argument("--smtp_port", type=int, default=DEFAULT_SMTP_PORT,
                        help=f"Port of the real SMTP server (default: {DEFAULT_SMTP_PORT})")
    parser.add_argument("--timeout_duration", type=int, default=DEFAULT_TIMEOUT,
                        help=f"Timeout duration for inactive connections in seconds (default: {DEFAULT_TIMEOUT})")
    parser.add_argument("--encryption", action='store_true',
                        help="Enable encryption (requires username and password)")

    args = parser.parse_args()

    # Set up signal handling for graceful shutdown
    # signal.signal(signal.SIGINT, shutdown_handler)   # Handle CTRL+C
    # signal.signal(signal.SIGTERM, shutdown_handler)  # Handle SIGTERM for production
    # Prompt for username and password if encryption is enabled
    username, password = None, None
    if args.encryption:
        username = input("Enter SMTP username: ")
        password = getpass.getpass("Enter SMTP password: ") 

    try:
        # Validate CLI inputs before starting
        if validate_args(args, username, password):
            logger.info("Starting SMTP Proxy with validated arguments")
            start_proxy(args.proxy_addr, args.proxy_port, args.smtp_server, args.smtp_port, args.timeout_duration, username, password)
    except ValueError as ve:
        logger.error(f"Invalid arguments: {ve}")
    except Exception as e:
        logger.error(f"Unexpected error: {e}")
    finally:
        logger.info("SMTP Proxy is fully stopped.")
        sys.exit(0)
