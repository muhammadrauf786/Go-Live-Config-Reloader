# Product Requirements Document (PRD)

**Project Title:** Go Custom Config Reloader (Go Live Config Reloader)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** DevOps, Backend Engineers.

## 1. Executive Summary & Objective
High-availability AI microservices cannot afford to restart simply to update configuration values (like rate limits or new API keys). This project implements a custom Go Config Reloader that watches a JSON configuration file for changes (using a polling loop or file system notifications) and safely updates the running application's state using an atomic pointer.

## 2. Core Features & Capabilities
- **File Watching:** Periodically polls the `config.json` file's `ModTime` to detect updates.
- **Atomic Swap:** Uses `sync/atomic` to safely swap the configuration pointer without acquiring a blocking mutex during reads.
- **Graceful Parsing:** If the updated file is malformed, the reloader logs an error and retains the previous known-good configuration.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `sync/atomic`, `os`, `encoding/json`, `time`, `testing`

### 3.1 Required Directory Structure
```text
Go_Live_Config_Reloader/
├── Go_Live_Config_Reloader_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── config.json
├── reloader/
│   └── live_reloader.go
└── reloader/
    └── live_reloader_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Systems / Operations.
- **Commit Strategy:** 
  - `init go live config reloader project`
  - `implement atomic pointer swap for configurations`
  - `add file polling and fallback logic on json error`

## 5. Security & Edge Cases
- **Missing File:** Retries transparently if the file temporarily disappears during an overwrite.
- **Partial Writes:** Recovers if it reads a file exactly while it is being written (JSON parsing will fail, and it will keep the old config).
