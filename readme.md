# VigilantGo: High-Performance Concurrent Port Scanner

A lightweight, high-speed network service discovery tool built in Go. This project demonstrates advanced Go concurrency patterns and network-layer interaction for cybersecurity reconnaissance.

## 🚀 Features
- **Extreme Speed:** Scans thousands of ports in seconds using a controlled **Worker Pool** architecture.
- **Service Fingerprinting:** Extracts "Banner" metadata from open ports (e.g., SSH versions, HTTP Server headers).
- **Resource Efficient:** Utilizes Go Channels and `sync.WaitGroups` to manage 100+ concurrent probes without OS resource exhaustion.
- **Pragmatic Networking:** Implements strict TCP timeouts to handle "filtered" or "dead" ports gracefully.

## 🛠️ Technical Highlights
- **Concurrency Model:** Implements the Worker Pool pattern to throttle goroutines, ensuring high throughput while remaining network-friendly.
- **Application Layer Probing:** Beyond simple TCP handshakes, the tool interacts with Layer 7 (HTTP/SSH) to identify risk signals.
- **Zero Dependencies:** Built entirely using the Go Standard Library (`net`, `sync`, `bufio`).

## 📦 Installation & Usage

1. **Clone the repo:**
   ```bash
   git clone [https://github.com/musa/go-shield.git](https://github.com/musa/go-shield.git)
   cd # Go-Shield: High-Performance Concurrent Port Scanner

A lightweight, high-speed network service discovery tool built in Go. This project demonstrates advanced Go concurrency patterns and network-layer interaction for cybersecurity reconnaissance.

## 🚀 Features
- **Extreme Speed:** Scans thousands of ports in seconds using a controlled **Worker Pool** architecture.
- **Service Fingerprinting:** Extracts "Banner" metadata from open ports (e.g., SSH versions, HTTP Server headers).
- **Resource Efficient:** Utilizes Go Channels and `sync.WaitGroups` to manage 100+ concurrent probes without OS resource exhaustion.
- **Pragmatic Networking:** Implements strict TCP timeouts to handle "filtered" or "dead" ports gracefully.

## 🛠️ Technical Highlights
- **Concurrency Model:** Implements the Worker Pool pattern to throttle goroutines, ensuring high throughput while remaining network-friendly.
- **Application Layer Probing:** Beyond simple TCP handshakes, the tool interacts with Layer 7 (HTTP/SSH) to identify risk signals.
- **Zero Dependencies:** Built entirely using the Go Standard Library (`net`, `sync`, `bufio`).

## 📦 Installation & Usage

1. **Clone the repo:**
   ```bash
   git clone [https://github.com/musa/go-shield.git](https://github.com/musa/go-shield.git)
   cd go-shield