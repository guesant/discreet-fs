# Mount lifecycle

An active mount needs a process to serve filesystem requests. On Linux, choose
an execution mode each time you mount, including when using a saved profile.

- **Foreground.** The invoking process serves the mount until unmounted. Use this
  mode with a terminal or service manager. Ctrl+C or SIGTERM requests a normal
  unmount.
- **Background.** A separate session runs the same executable as an internal
  worker. The launcher waits up to 30 seconds for readiness. After a successful
  start, the worker keeps serving if the launcher or management UI exits.

```mermaid
sequenceDiagram
    participant UI as CLI or TUI
    participant Worker as Background worker
    participant FUSE as Linux FUSE
    UI->>Worker: Start with validated configuration
    Worker->>FUSE: Initialize mount
    alt Ready
        FUSE-->>Worker: Mount ready
        Worker-->>UI: Confirm readiness
        Note over Worker,FUSE: Continue serving independently
    else Failed or timed out
        Worker-->>UI: Startup fails
    end
```

The Linux adapter uses the system mount table as its registry. Mount metadata is queried from the
active filesystem. An unexpected process exit can leave a disconnected mount
entry that still needs unmounting. The [mount guide](../guides/mounting.md)
covers inspection, refresh, and native unmounting.
