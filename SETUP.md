# Reddit JSON Proxy — Setup Guide

## Option 1: Download Pre-built Binary (Easiest — No Install Needed)

Go to the **Releases** page on GitHub:
**https://github.com/kolegadev/reddit-scraper/releases**

Download the file for your operating system:

| Your Computer | Download |
|---|---|
| **Windows** | `reddit-proxy-windows.exe` |
| **macOS (Intel)** | `reddit-proxy-mac-intel` |
| **macOS (Apple Silicon / M1/M2/M3)** | `reddit-proxy-mac-arm` |
| **Linux** | `reddit-proxy-linux` |

### After Downloading:

**Windows:**
1. Open the folder where you downloaded the file
2. Double-click `reddit-proxy-windows.exe`
3. If Windows shows a security warning, click **More info** → **Run anyway**
4. A black window opens — leave it open, that's the proxy running
5. Open your browser and go to: `http://localhost:8080/r/technology/hot/.json`

**macOS:**
1. Open **Terminal** (search "Terminal" in Spotlight)
2. Drag the downloaded file into the Terminal window
3. Press Enter — if it says "cannot be opened", run:
   ```
   chmod +x ~/Downloads/reddit-proxy-mac-arm
   ~/Downloads/reddit-proxy-mac-arm
   ```
4. Leave Terminal open
5. Open Safari/Chrome and go to: `http://localhost:8080/r/technology/hot/.json`

**Linux:**
1. Open a terminal
2. Run:
   ```
   chmod +x ~/Downloads/reddit-proxy-linux
   ~/Downloads/reddit-proxy-linux
   ```
3. Leave terminal open
4. Open browser: `http://localhost:8080/r/technology/hot/.json`

---

## Option 2: Build from Source (Requires Go)

### Step 1 — Install Go (if you don't have it)

- **Windows:** Download from https://go.dev/dl/ → run installer → restart terminal
- **macOS:** Run `brew install go` (if you have Homebrew) or download from https://go.dev/dl/
- **Linux:** Run `sudo apt install golang-go` or download from https://go.dev/dl/

Verify: open a terminal and type `go version` — should show something like `go 1.21.x`

### Step 2 — Download & Build

```bash
# Clone the repo
git clone https://github.com/kolegadev/reddit-scraper.git
cd reddit-scraper

# Build it
go build -o reddit-proxy .

# Run it
./reddit-proxy
```

### Step 3 — Open Your Browser

Go to: `http://localhost:8080/r/technology/hot/.json`

---

## How to Use It

The proxy runs on your machine at `http://localhost:8080`. Just open any of these URLs in your browser:

### Browse Posts
| What you want | URL |
|---|---|
| Hot posts (default) | `http://localhost:8080/r/wallstreetbets/hot/.json?limit=10` |
| Newest posts | `http://localhost:8080/r/wallstreetbets/new/.json?limit=25` |
| Top posts this week | `http://localhost:8080/r/bitcoin/top/.json?t=week&limit=25` |
| Top posts this month | `http://localhost:8080/r/bitcoin/top/.json?t=month&limit=25` |
| Top posts all time | `http://localhost:8080/r/bitcoin/top/.json?t=all&limit=25` |

### Search a Subreddit
| What you want | URL |
|---|---|
| Search posts | `http://localhost:8080/r/bitcoin/search/.json?q=etf&sort=new&limit=25` |
| Search with flair | `http://localhost:8080/r/wallstreetbets/search/.json?q=DD&sort=relevance&limit=10` |

### Get Comments on a Post
| What you want | URL |
|---|---|
| Post + all comments | `http://localhost:8080/r/bitcoin/comments/POST_ID/.json` |

Replace `POST_ID` with the actual Reddit post ID (e.g., `1k4abc2`)

### Pagination (Load More)
Look for `"after": "t3_xxxxx"` in the response. Add it to your URL:
```
http://localhost:8080/r/wallstreetbets/hot/.json?limit=25&after=t3_abc123
```

### Available Query Parameters
| Param | What it does | Values |
|---|---|---|
| `limit` | How many posts to return | 1–100 (default: 25) |
| `after` | Load next page | Value from previous response's `"after"` field |
| `before` | Load previous page | Value from previous response's `"before"` field |
| `t` | Time range (for `/top/`) | `hour`, `day`, `week`, `month`, `year`, `all` |
| `q` | Search query | Any text |
| `sort` | Sort order | `relevance`, `hot`, `top`, `new` |
| `type` | Content type (for search) | `sr`, `link`, `user` |

---

## Running on a Different Port

If port 8080 is already in use on your machine:

**Windows:**
```
set PORT=3000
reddit-proxy-windows.exe
```

**macOS/Linux:**
```
PORT=3000 ./reddit-proxy
```

Then use `http://localhost:3000/...` instead.

---

## Keeping It Running in the Background

You don't want to leave a terminal window open forever. Here's how to run it in the background:

### macOS (using launchd — starts automatically on boot)

Open Terminal and run:
```bash
# Create the service file
cat > ~/Library/LaunchAgents/com.redditproxy.plist << 'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.redditproxy</string>
    <key>ProgramArguments</key>
    <array>
        <string>/Users/YOUR_USERNAME/path/to/reddit-proxy</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
</dict>
</plist>
EOF

# Load it (starts immediately + auto-starts on boot)
launchctl load ~/Library/LaunchAgents/com.redditproxy.plist
```
> ⚠️ Replace `/Users/YOUR_USERNAME/path/to/reddit-proxy` with the actual full path to the binary.

To stop it: `launchctl unload ~/Library/LaunchAgents/com.redditproxy.plist`

### Windows (using Task Scheduler — starts on login)

1. Press `Win + R`, type `taskschd.msc`, press Enter
2. Click **Create Task** (not Basic Task)
3. **General tab:** Name it "Reddit Proxy", check "Run whether user is logged on or not"
4. **Triggers tab:** Click New → "At log on" → OK
5. **Actions tab:** Click New → Action: "Start a program" → Browse to your `reddit-proxy-windows.exe`
6. **Conditions tab:** Uncheck "Start only if on AC power"
7. Click **OK** → Enter your Windows password when prompted

### Linux (using systemd — starts automatically on boot)

```bash
# Create service file
sudo cat > /etc/systemd/system/reddit-proxy.service << 'EOF'
[Unit]
Description=Reddit JSON Proxy
After=network.target

[Service]
ExecStart=/home/YOUR_USERNAME/reddit-scraper/reddit-proxy
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

# Enable and start
sudo systemctl enable reddit-proxy
sudo systemctl start reddit-proxy

# Check it's running
sudo systemctl status reddit-proxy
```

---

## Troubleshooting

| Problem | Solution |
|---|---|
| "address already in use" | Another app uses port 8080. Use a different port: `PORT=3000 ./reddit-proxy` |
| "connection refused" | The proxy isn't running. Start it again. |
| Browser shows Reddit HTML instead of JSON | Reddit blocked the request. Make sure you're running on your home internet (not a VPN/office network) |
| 403 Forbidden | Same as above — residential IP required |
| Empty JSON response `{}` | The subreddit name might be wrong, or it's a private/restricted subreddit |
| "permission denied" on macOS/Linux | Run `chmod +x reddit-proxy` first |

---

## Stopping the Proxy

If you're running it in a terminal window, just press **Ctrl + C** in that window.
