package seed

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedLinuxMasteryTrack seeds the Linux Mastery learning track.
// Idempotent — safe to call multiple times.
func SeedLinuxMasteryTrack(ctx context.Context, pool *pgxpool.Pool) error {
	// Look up the map ID
	var mapID string
	err := pool.QueryRow(ctx, `SELECT id FROM competency_maps WHERE slug = 'devops-sre-v2'`).Scan(&mapID)
	if err != nil {
		return fmt.Errorf("lookup devops-sre-v2 map: %w", err)
	}

	// --- Track ---
	trackID := upsertUUID(ctx, pool, `
		INSERT INTO tracks (map_id, slug, name, description, total_weeks, is_active, sort_order)
		VALUES ($1, 'linux-mastery', 'Linux Mastery', 'Master Linux system administration through structured learning', 8, TRUE, 1)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`, mapID)
	if trackID == "" {
		return fmt.Errorf("failed to create or get track")
	}

	// --- Week 1 ---
	weekID := upsertUUID(ctx, pool, `
		INSERT INTO track_weeks (track_id, week_number, title, description)
		VALUES ($1, 1, 'Process Fundamentals & /proc', 'Learn about the /proc filesystem, process states, memory pressure, OOM killer, and dmesg')
		ON CONFLICT (track_id, week_number) DO UPDATE SET title = EXCLUDED.title
		RETURNING id
	`, trackID)

	// Look up skill IDs
	skillIDs := make(map[string]string)
	skills := []string{"proc-filesystem", "process-states", "memory-pressure-psi", "oom-killer", "dmesg"}
	for _, slug := range skills {
		var id string
		err := pool.QueryRow(ctx, `SELECT id FROM skills WHERE slug = $1`, slug).Scan(&id)
		if err == nil {
			skillIDs[slug] = id
		}
	}

	// --- Lessons ---

	// Lesson 1: The /proc filesystem
	lesson1ID := insertLesson(ctx, pool, weekID, 1, "The /proc filesystem", skillIDs["proc-filesystem"], 20, procLessonContent)
	insertCheckpoints(ctx, pool, lesson1ID, []checkpointDef{
		{order: 1, qType: "mc", question: "Where does the Linux kernel store real-time process information?",
			opts: []string{"/etc/proc", "/proc/<PID>/", "/var/run/<PID>/", "/sys/kernel/proc/"},
			correctIdx: 1, explanation: "/proc/<PID>/ is a virtual directory maintained by the kernel for each running process. It contains status, memory maps, open file descriptors, and environment variables."},
		{order: 2, qType: "mc", question: "Which file in /proc/<PID>/ shows all open file descriptors for a process?",
			opts: []string{"status", "maps", "fd/", "cmdline"},
			correctIdx: 2, explanation: "/proc/<PID>/fd/ is a directory containing symbolic links — one per open file descriptor. Each link points to the actual file, socket, or device."},
	})

	// Lesson 2: Process States
	lesson2ID := insertLesson(ctx, pool, weekID, 2, "Process States and What They Mean", skillIDs["process-states"], 20, processStatesContent)
	insertCheckpoints(ctx, pool, lesson2ID, []checkpointDef{
		{order: 1, qType: "mc", question: "A process is in D state. You run kill -9 <PID>. What happens?",
			opts: []string{"The process is killed immediately", "The process receives SIGKILL but stays alive until I/O completes", "Nothing — SIGKILL cannot be delivered to a D-state process", "The kernel moves it to Z state"},
			correctIdx: 2, explanation: "D (uninterruptible sleep) means the process is inside a kernel I/O operation. Signals including SIGKILL are not delivered until the process returns from the kernel. You must resolve the underlying I/O blockage."},
		{order: 2, qType: "mc", question: "What is the correct way to eliminate zombie processes?",
			opts: []string{"kill -9 <zombie PID>", "Kill the parent process so init can reap the zombie", "Reboot the system", "Send SIGCHLD to the zombie"},
			correctIdx: 1, explanation: "Zombies cannot be killed directly — they have already exited. The parent must call wait() to collect the exit status. If the parent is stuck or buggy, killing the parent causes init (PID 1) to adopt and reap the zombie."},
	})

	// Lesson 3: Memory Pressure and PSI
	lesson3ID := insertLesson(ctx, pool, weekID, 3, "Memory Pressure and PSI", skillIDs["memory-pressure-psi"], 25, psiContent)
	insertCheckpoints(ctx, pool, lesson3ID, []checkpointDef{
		{order: 1, qType: "mc", question: `What does the "full" line in /proc/pressure/memory measure?`,
			opts: []string{"Total memory pages fully utilized", "Time periods where ALL runnable tasks were stalled on memory", "Memory pages fully committed to processes", "The time the memory subsystem was fully initialized"},
			correctIdx: 1, explanation: `"full" means all runnable tasks were simultaneously stalled waiting for memory reclaim. This is the serious signal — no work is being done. Even a small non-zero value on avg10 indicates active memory pressure impacting performance.`},
		{order: 2, qType: "mc", question: "A container has memory.max=2Gi. The host shows 24GB available. The container is OOM-killing. What is the relevant memory limit?",
			opts: []string{"24 GB — the host's available memory", "2 GiB — the cgroup memory.max limit", "The sum of both limits", "Whichever limit is higher"},
			correctIdx: 1, explanation: "Containers run under cgroup memory limits. memory.max enforces a hard ceiling regardless of host memory. When the container's working set exceeds 2 GiB, the OOM killer fires — the 24 GB on the host is irrelevant to this container."},
	})

	// Lesson 4: OOM Killer
	lesson4ID := insertLesson(ctx, pool, weekID, 4, "The OOM Killer", skillIDs["oom-killer"], 20, oomContent)
	insertCheckpoints(ctx, pool, lesson4ID, []checkpointDef{
		{order: 1, qType: "mc", question: "A Docker container exits with code 137. What does this indicate?",
			opts: []string{"The application crashed with an unhandled exception", "The container was killed by SIGKILL — most likely an OOM kill", "The container's entrypoint exited normally with status 9", "A Docker daemon error"},
			correctIdx: 1, explanation: "Exit code 137 = 128 + 9. Codes above 128 indicate the process was killed by a signal. Signal 9 is SIGKILL. This is the signature of an OOM kill. Check dmesg -T | grep 'killed process' to confirm."},
		{order: 2, qType: "mc", question: "What does oom_score_adj = -1000 do to a process?",
			opts: []string{"Makes it the first candidate for OOM killing", "Makes it OOM-immune — the kernel will not kill it", "Doubles its memory allocation", "Prevents it from allocating more memory"},
			correctIdx: 1, explanation: "oom_score_adj = -1000 floors the process's OOM score to 0, making the kernel refuse to kill it. This is used for critical system daemons where killing them would leave the system unmanageable."},
	})

	// Lesson 5: dmesg
	lesson5ID := insertLesson(ctx, pool, weekID, 5, "Using dmesg for Kernel Diagnostics", skillIDs["dmesg"], 15, dmesgContent)
	insertCheckpoints(ctx, pool, lesson5ID, []checkpointDef{
		{order: 1, qType: "mc", question: "You want to find all OOM kill events since the system booted. Which command do you run?",
			opts: []string{"dmesg | grep OOM", "dmesg -T | grep -i 'killed process'", "journalctl --priority=err", "cat /var/log/oom.log"},
			correctIdx: 1, explanation: "dmesg -T outputs the kernel ring buffer with human-readable timestamps. OOM kill events contain \"Killed process\" in the message. The -T flag is essential for correlation with application logs."},
		{order: 2, qType: "mc", question: "Why should you always use dmesg -T instead of plain dmesg in production diagnosis?",
			opts: []string{"dmesg -T shows more messages", "dmesg -T uses human-readable wall clock times instead of seconds since boot, enabling correlation with application logs", "dmesg -T runs faster", "dmesg -T writes to a log file"},
			correctIdx: 1, explanation: "Plain dmesg shows seconds since boot. When diagnosing an incident, you need to correlate kernel events with application logs and monitoring alerts — all of which use wall clock time. dmesg -T converts the timestamps."},
	})

	// --- Quiz for Week 1 ---
	quizID := upsertUUID(ctx, pool, `
		INSERT INTO quizzes (track_week_id, title)
		VALUES ($1, 'Process & Memory Fundamentals Quiz')
		ON CONFLICT (track_week_id) DO UPDATE SET title = EXCLUDED.title
		RETURNING id
	`, weekID)

	quizQuestions := []struct {
		order       int
		question    string
		opts        []string
		correctIdx  int
		explanation string
	}{
		{1, "What file in /proc/<PID>/ shows the process's open file descriptors?",
			[]string{"status", "maps", "fd/", "environ"}, 2,
			"/proc/<PID>/fd/ is a directory of symlinks to open file descriptors."},
		{2, "A process is stuck in D state for 10 minutes. What is the most likely cause?",
			[]string{"High CPU usage", "Waiting on kernel I/O (disk or NFS)", "Memory pressure", "Network timeout"}, 1,
			"D (uninterruptible sleep) means the process is inside a kernel operation waiting for I/O to complete. It cannot be killed until the I/O resolves."},
		{3, "pgrep nginx returns no output. What does this tell you?",
			[]string{"nginx is running but hidden", "No process named nginx is currently running", "nginx is in zombie state", "pgrep needs sudo"}, 1,
			"pgrep searches the process table by name. No output means no matching process was found — nginx is not running."},
		{4, "Which /proc/pressure/memory line indicates that ALL tasks stopped making progress?",
			[]string{"some", "full", "all", "blocked"}, 1,
			"\"full\" means every runnable task was simultaneously stalled on memory reclaim. Even a small non-zero avg10 value is a serious signal."},
		{5, "A container exits with code 137. Your first diagnostic command should be?",
			[]string{"docker logs container", "dmesg -T | grep -i 'killed process'", "free -m", "cat /proc/meminfo"}, 1,
			"Exit code 137 = SIGKILL. Check the kernel ring buffer for OOM kill events. docker logs only shows application output, not kernel-level kills."},
	}

	for _, qq := range quizQuestions {
		optsJSON, _ := json.Marshal(qq.opts)
		_, _ = pool.Exec(ctx, `
			INSERT INTO quiz_questions (quiz_id, order_index, question, question_type, options, correct_index, explanation)
			VALUES ($1, $2, $3, 'mc', $4, $5, $6)
			ON CONFLICT (quiz_id, order_index) DO UPDATE SET question = EXCLUDED.question
		`, quizID, qq.order, qq.question, optsJSON, qq.correctIdx, qq.explanation)
	}

	return nil
}

// --- lesson content constants ---

const procLessonContent = `# The /proc filesystem

The /` + "`proc`" + ` filesystem is not a real filesystem. It exists only in memory, maintained by the kernel, and provides a window into the running system.

## What lives in /proc

Every running process has a directory at /` + "`proc/<PID>/`" + `. Inside you will find:

- ` + "`cmdline`" + ` — the full command that started the process
- ` + "`status`" + ` — human-readable process state, memory usage, UIDs
- ` + "`fd/`" + ` — symbolic links to every open file descriptor
- ` + "`maps`" + ` — memory mappings, including shared libraries
- ` + "`environ`" + ` — the process's environment variables at launch

## System-wide information

Beyond per-process directories, /proc exposes system state:

- ` + "`/proc/meminfo`" + ` — RAM usage, swap, buffer/cache breakdown
- ` + "`/proc/vmstat`" + ` — virtual memory statistics since boot
- ` + "`/proc/sys/`" + ` — tunable kernel parameters (writable via sysctl)
- ` + "`/proc/net/tcp`" + ` — TCP socket table

## Reading /proc

All /proc files are plain text. You read them with ` + "`cat`" + `, ` + "`grep`" + `, or any standard tool. No special driver or library needed.

` + "```" + `
cat /proc/$(pgrep nginx)/status
grep VmRSS /proc/$(pgrep nginx)/status
` + "```" + `

The key insight: if you want to understand what a process is doing, /` + "`proc`" + ` is always your first stop.`

const processStatesContent = `# Process States

Every process in the kernel is always in one of these states, visible in the ` + "`ps`" + ` STAT column and ` + "`top`" + ` S column:

| Code | State | Meaning |
|------|-------|---------|
| R | Running | Actively using the CPU or runnable |
| S | Sleeping | Waiting for an event (interruptible) |
| D | Uninterruptible sleep | Waiting on kernel I/O — **cannot be killed** |
| Z | Zombie | Exited but parent hasn't called wait() |
| T | Stopped | Paused by SIGSTOP or a debugger |

## The D state is special

A process in D state cannot be killed with SIGKILL. It is inside the kernel waiting for something — usually disk I/O or NFS. This is why a server with heavy I/O can accumulate D-state processes and become unresponsive: you cannot terminate them, you have to fix the underlying I/O issue.

` + "```" + `
ps aux | awk '$8 == "D" {print $0}'
` + "```" + `

## Zombie processes

A zombie has exited but its parent hasn't collected its exit status. The fix is always at the parent — if the parent is also stuck or buggy, you may need to kill the parent to allow init to reap the zombie.

` + "```" + `
ps aux | grep Z
` + "```" + `

The zombie state itself consumes almost no resources — only a PID. But accumulating thousands of zombies eventually exhausts the PID namespace.`

const psiContent = `# Memory Pressure and PSI

Free memory is not what matters. **Available** memory is what matters. And even that doesn't tell you whether the system is under pressure.

## The problem with free -m

` + "```" + `
free -m
              total  used  free  shared  buff/cache  available
Mem:           32000  8000  2000    400       22000     21600
` + "```" + `

This output shows 2 GB "free" but 22 GB "available." The difference is the page cache — Linux uses spare memory to cache disk reads. When an application needs memory, the kernel reclaims page cache. The "available" number estimates how much can be reclaimed quickly.

But inside a container with a memory.max limit of 2 GB, the host's available memory is irrelevant. The container's cgroup is what constrains it.

## Pressure Stall Information (PSI)

PSI, added in Linux 4.20, measures the actual cost of memory pressure as wasted CPU time.

` + "```" + `
cat /proc/pressure/memory
some avg10=0.00 avg60=0.13 avg300=0.05 total=1247
full avg10=0.00 avg60=0.00 avg300=0.01 total=311
` + "```" + `

- **some**: at least one task was stalled waiting for memory
- **full**: ALL runnable tasks were stalled (serious — work stopped completely)
- **avg10/60/300**: exponentially weighted averages over 10s, 60s, 5min windows

When ` + "`full avg10 > 0`" + `, the system is actively losing time to memory pressure right now.

## Why this beats free -m

` + "`free -m`" + ` tells you how much memory exists. PSI tells you whether the system is suffering because of memory. A system with 1 GB free and full avg10=0.00 is healthy. A system with 8 GB free and full avg10=2.50 is in trouble.`

const oomContent = `# The OOM Killer

When the kernel cannot reclaim enough memory to satisfy an allocation, it invokes the OOM killer — it selects a process to terminate so memory can be freed.

## How to confirm an OOM kill

The first command you run when a container exits unexpectedly:

` + "```" + `
dmesg -T | grep -i "killed process"
` + "```" + `

An OOM kill looks like this in the kernel ring buffer:

` + "```" + `
[Mon May 20 14:23:11 2024] oom-kill:constraint=MEMCG,nodemask=(null),
  cpuset=checkout-7f9,mems_allowed=0,oom_memcg=/system.slice/docker-abc123.scope,
  task_memcg=/system.slice/docker-abc123.scope,task=node,pid=8291,uid=0
[Mon May 20 14:23:11 2024] Out of memory: Killed process 8291 (node) total-vm:1048576kB,
  anon-rss:983040kB, file-rss:12288kB, shmem-rss:0kB, UID:0 pgtables:2048kB oom_score_adj:0
` + "```" + `

The exit code in Docker is **137** (128 + 9, where 9 = SIGKILL).

## oom_score_adj

Every process has an ` + "`/proc/<PID>/oom_score`" + ` between 0 and 1000. Higher score = more likely to be killed. You can adjust this with ` + "`oom_score_adj`" + ` (-1000 to +1000):

- ` + "`-1000`" + `: OOM-immune (used for critical daemons like sshd)
- ` + "`0`" + `: default, score based on memory usage
- ` + "`+1000`" + `: kill this first

## Container OOM vs host OOM

Inside a container, the OOM killer is triggered by the cgroup memory.max limit. This is a container-level OOM, reported in ` + "`dmesg`" + ` with ` + "`constraint=MEMCG`" + `. The host's total memory is not relevant.`

const dmesgContent = `# dmesg — The Kernel Ring Buffer

The kernel maintains a circular buffer of messages generated since boot. ` + "`dmesg`" + ` reads this buffer. It is the first place to look after any unexpected process termination, hardware event, or system instability.

## Basic usage

` + "```" + `
dmesg -T          # Human-readable timestamps (not the default)
dmesg -T | tail   # Last few messages
dmesg -T | grep -i "error|warn|fail|killed"
` + "```" + `

## Filtering by severity

` + "```" + `
dmesg -l err,warn   # Show only errors and warnings
dmesg -l info       # Informational messages
` + "```" + `

## Essential patterns

` + "```" + `bash
# OOM kills
dmesg -T | grep -i "killed process"

# Hardware errors
dmesg -T | grep -i "machine check|hardware error|uncorrected"

# Network interface events
dmesg -T | grep -i "eth|ens|link"

# Filesystem errors
dmesg -T | grep -i "ext4|xfs|I/O error"
` + "```" + `

## dmesg timestamp caveats

Default ` + "`dmesg`" + ` shows seconds since boot, not wall clock time. Always use ` + "`dmesg -T`" + ` for production diagnosis so you can correlate with application logs and monitoring.

The kernel ring buffer is circular — old messages get overwritten when it fills. For persistent kernel logs, check ` + "`/var/log/kern.log`" + ` or ` + "`journalctl -k`" + `.`

// --- helpers ---

type checkpointDef struct {
	order       int
	qType       string
	question    string
	opts        []string
	correctIdx  int
	explanation string
}

func insertLesson(ctx context.Context, pool *pgxpool.Pool, weekID string, lessonNumber int, title string, skillID string, estMinutes int, content string) string {
	return upsertUUID(ctx, pool, `
		INSERT INTO lessons (track_week_id, skill_id, lesson_number, title, content, estimated_minutes)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (track_week_id, lesson_number) DO UPDATE SET title = EXCLUDED.title
		RETURNING id
	`, weekID, nullIfEmpty(skillID), lessonNumber, title, content, estMinutes)
}

func insertCheckpoints(ctx context.Context, pool *pgxpool.Pool, lessonID string, checkpoints []checkpointDef) {
	for _, cp := range checkpoints {
		optsJSON, _ := json.Marshal(cp.opts)
		_, _ = pool.Exec(ctx, `
			INSERT INTO lesson_checkpoints (lesson_id, order_index, question, question_type, options, correct_index, explanation)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (lesson_id, order_index) DO UPDATE SET question = EXCLUDED.question
		`, lessonID, cp.order, cp.question, cp.qType, optsJSON, cp.correctIdx, cp.explanation)
	}
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
