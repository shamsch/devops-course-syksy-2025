# COMP.SE.140 Exercise 1 Report
## Docker-compose and Microservices Implementation

### Basic Platform Information

**Hardware/Virtual Machine:**
- Apple Silicon (ARM64) MacBook Air
- Operating System: macOS 15.6 (Darwin 24.6.0)

**Software Versions:**
- Docker: 28.0.4 (build b8034c0)
- Docker Compose: v2.34.0-desktop.1

### System Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                  Host Machine (macOS)                      │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │           Docker Network: microservices-network     │   │
│  │                                                     │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌────────────┐ │   │
│  │  │   Service1   │  │   Service2   │  │  Storage   │ │   │
│  │  │  (Python)    │  │    (Go)      │  │ (Clojure)  │ │   │
│  │  │              │  │              │  │            │ │   │
│  │  │ FastAPI      │  │ net/http     │  │ Ring       │ │   │
│  │  │ Port: 8199   │  │ Port: 8080   │  │ Port: 3000 │ │   │
│  │  │              │  │              │  │            │ │   │
│  │  └──────────────┘  └──────────────┘  └────────────┘ │   │
│  │         │                 │               │        │   │
│  │         └─────────────────┼───────────────┘        │   │
│  │                           │                        │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────┐              ┌──────────────────────┐  │
│  │   vStorage      │              │    storage-data      │  │
│  │   Volume        │              │     Volume           │  │
│  │  ./vstorage     │              │   (Container)        │  │
│  └─────────────────┘              └──────────────────────┘  │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Service IP Addresses (Internal Docker Network):**
- Service1: Dynamic IP (accessible via hostname "service1")
- Service2: Dynamic IP (accessible via hostname "service2")
- Storage: Dynamic IP (accessible via hostname "storage")

### Analysis of Status Records

**Measured Metrics:**
1. **Uptime**: Container uptime since process start (measured in hours)
2. **Free Disk Space**: Available disk space in root filesystem (measured in MBytes)

**Relevance Analysis:**
- **Uptime measurement**: Measures container process uptime, not host system uptime. This is relevant for monitoring service availability and restart behavior.
- **Disk space measurement**: Measures available space in the container's root filesystem. This is relevant for preventing out-of-disk scenarios but may not reflect actual storage constraints.

**Improvements:**
1. **Memory usage**: Add RAM consumption metrics
2. **CPU utilization**: Include CPU usage percentage
3. **Network statistics**: Monitor network I/O
4. **Application-specific metrics**: Include request count, response times
5. **Health checks**: Add endpoint health status
6. **Host vs Container metrics**: Distinguish between host and container resource usage

### Persistent Storage Solutions Analysis

#### 1. vStorage Volume (Host Directory Mount)

**Implementation:**
- Docker volume mounted to `./vstorage` on host
- File: `logs.txt` shared across all services

**Advantages:**
- Simple implementation and debugging
- Direct host filesystem access
- Easy backup and inspection
- No additional container overhead

**Disadvantages:**
- Platform-dependent (path issues on different OS)
- Security concerns (direct host access)
- Not suitable for distributed systems
- Violates container isolation principles
- File permission issues across different containers

#### 2. Storage Service Container

**Implementation:**
- Dedicated Clojure service with REST API
- Internal Docker volume for persistence
- HTTP endpoints: POST/GET `/log`

**Advantages:**
- True service-oriented architecture
- Platform-independent solution
- Better security through API abstraction
- Scalable and distributed-system friendly
- Proper separation of concerns

**Disadvantages:**
- Additional complexity and overhead
- Single point of failure without clustering
- Network dependency for storage operations
- Requires proper error handling and retry logic

### Teacher Instructions for Cleanup

**To clean persistent storage:**

1. **vStorage cleanup:**
   ```bash
   rm -f ./vstorage/logs.txt
   # Or simply:
   echo "" > ./vstorage/logs.txt
   ```

2. **Storage service cleanup:**
   ```bash
   docker-compose down
   docker volume rm exercise1_storage-data
   docker-compose up --build
   ```

3. **Complete cleanup (all data and containers):**
   ```bash
   docker-compose down -v
   docker system prune -f
   ```

### Implementation Challenges

**Most Difficult Aspects:**
1. **Service Communication**: Configuring proper Docker networking between services
2. **Volume Management**: Understanding the difference between bind mounts and named volumes
3. **Dependency Management**: Ensuring services start in correct order and wait for dependencies
4. **Multi-language Integration**: Managing different build processes for Python, Go, and Clojure

**Main Problems Encountered:**
1. **Build Issues**: Go compilation errors due to unused imports
2. **Network Configuration**: Initial connectivity issues between services
3. **Volume Permissions**: File access permissions across different container users
4. **Timing Issues**: Services attempting to communicate before dependencies are ready

### Technical Implementation Details

**Service1 (Python/FastAPI):**
- Proxy functionality with HTTP client (httpx)
- System metrics collection using `shutil.disk_usage()` and process uptime
- Dual logging to both storage solutions
- Error handling for service communication

**Service2 (Go):**
- Lightweight HTTP server using standard library
- System calls for disk usage via `syscall.Statfs_t`
- Concurrent logging to multiple storage backends
- Efficient binary compilation with multi-stage Docker build

**Storage (Clojure):**
- Ring/Compojure web framework
- File-based persistence with atomic writes
- RESTful API design with proper content types
- Functional programming approach to request handling

### Conclusion

This exercise successfully demonstrates microservices architecture using Docker Compose with three different programming languages. The implementation showcases container networking, persistent storage patterns, and service communication while highlighting the trade-offs between different architectural approaches.

The dual storage implementation provides insight into both simple (volume mounting) and sophisticated (service-based) persistence strategies, each with distinct advantages and use cases in real-world scenarios.