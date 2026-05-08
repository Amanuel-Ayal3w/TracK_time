const API_URL = "http://localhost:8080/events";
const FLUSH_INTERVAL_MS = 30000;
const LOG_PREFIX = "[tracker]";

interface TrackedTab {
  url: string;
  title: string;
  startTime: number;
}

let currentTab: TrackedTab | null = null;
let flushIntervalId: ReturnType<typeof setInterval> | null = null;

function log(message: string): void {
  console.log(`${LOG_PREFIX} ${message}`);
}

function isTrackableUrl(url: string): boolean {
  const skipPrefixes = [
    "chrome://",
    "chrome-extension://",
    "about:",
    "edge://",
    "moz-extension://",
    "chrome-search://",
  ];
  return !skipPrefixes.some((prefix) => url.startsWith(prefix));
}

async function flushCurrentTab(): Promise<void> {
  if (!currentTab) return;

  const now = Date.now();
  const durationSeconds = Math.round((now - currentTab.startTime) / 1000);

  if (durationSeconds <= 0) return;

  const cappedDuration = Math.min(durationSeconds, 120);

  const payload = {
    url: currentTab.url,
    title: currentTab.title,
    duration: cappedDuration,
  };

  log(`Flushing: ${currentTab.url} (${cappedDuration}s)`);

  currentTab.startTime = now;

  try {
    const response = await fetch(API_URL, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      log(`Failed to send event: ${response.status}`);
    }
  } catch (error) {
    log(`Network error sending event: ${error}`);
  }
}

function startTracking(url: string, title: string): void {
  if (!isTrackableUrl(url)) {
    log(`Skipping non-trackable URL: ${url}`);
    currentTab = null;
    return;
  }

  currentTab = {
    url,
    title,
    startTime: Date.now(),
  };

  log(`Now tracking: ${url}`);
}

async function handleTabChange(tabId: number): Promise<void> {
  await flushCurrentTab();

  try {
    const tab = await chrome.tabs.get(tabId);
    if (tab.url) {
      startTracking(tab.url, tab.title || "");
    }
  } catch (error) {
    log(`Error getting tab info: ${error}`);
    currentTab = null;
  }
}

chrome.tabs.onActivated.addListener((activeInfo) => {
  handleTabChange(activeInfo.tabId);
});

chrome.tabs.onUpdated.addListener((tabId, changeInfo, tab) => {
  if (changeInfo.url && currentTab) {
    chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
      if (tabs[0] && tabs[0].id === tabId) {
        flushCurrentTab().then(() => {
          startTracking(changeInfo.url!, tab.title || "");
        });
      }
    });
  }
});

chrome.windows.onFocusChanged.addListener((windowId) => {
  if (windowId === chrome.windows.WINDOW_ID_NONE) {
    log("Browser lost focus");
    flushCurrentTab().then(() => {
      currentTab = null;
    });
  } else {
    chrome.tabs.query({ active: true, windowId }, (tabs) => {
      if (tabs[0] && tabs[0].id !== undefined && tabs[0].url) {
        startTracking(tabs[0].url, tabs[0].title || "");
      }
    });
  }
});

flushIntervalId = setInterval(() => {
  flushCurrentTab();
}, FLUSH_INTERVAL_MS);

chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
  if (tabs[0] && tabs[0].id !== undefined && tabs[0].url) {
    startTracking(tabs[0].url, tabs[0].title || "");
  }
});

log("Service worker started");
