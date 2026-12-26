# activity-tracker

User actvity traker which slots and summerize user activity on a desktop.
Built to monitor personal activity and logging it in a calendar foramt.

# Quick Start
Run the tracker
```bash
go run cmd/tracker/main.go
```

# Components

This application has 5 major components:

1. Monitor: Monitor tracks user activity on desktop applications.
2. Collector: Collects different monitored data, such as: screenshots, app activity
3. Activity: Activity is an entity that is being monitored
4. Desktop: Desktop provides an interface for capturing different activity
5. Storage: Storage provides to load and store activites
6. HttpServer: Manages monitor state and log intervals

# Activity Slots

User monitored activites are pushed to slots based on the following logic:

- given a minimum monitor duration 'x' minutes (e.g. 10 minutes), the activity will be added to an independent slot in logs only when minimum activity registerd for an app is 'x' minutes.

### Example:

| Activity ID | Activity Key | App Name |    Start Time     | Last Active Time  | Duration | Active Work |
| :---------- | :----------: | :------: | :---------------: | :---------------: | :------: | ----------: |
| 1           |              |  App A   | Sun 15 Nov 3:40AM | Sun 15 Nov 3:45AM |    5m    |          5m |
| 2           |              |  App B   | Sun 15 Nov 3:45AM | Sun 15 Nov 3:55AM |   10m    |         10m |
| 1           |              |  App A   | Sun 15 Nov 3:55AM | Sun 15 Nov 4:00AM |    5m    |          5m |
| 3           |              |  App C   | Sun 15 Nov 4:00AM | Sun 15 Nov 5:00AM |    1h    |         30m |
| 1           |              |  App A   | Sun 15 Nov 5:00AM | Sun 15 Nov 5:30AM |   30m    |         20m |

# Future work:

- Provision of multiple monitors
  - ScreenMonitor: Captures screenshots periodically. [DONE]
    - Screenshots at configurable intervals
    - Records timestamps
    - Useful for visual activity history
  - AppActivityMonitor: Tracks which desktop application is active. [DONE]
    - Active application name
    - Window title
    - Time spent in each application
  - BrowserMonitor: Tracks browser activity.
    - Active browser tab
    - Website/domain
    - Time spent on a particular website
    - Tab title, where accessible
  - IdleMonitor: Detects whether the user is actively using the machine.
    - Keyboard/mouse inactivity duration
    - Idle start and end times
    - Active versus idle periods
  - SystemResourceMonitor: Tracks machine resource usage.
    - CPU utilization
    - Memory usage
    - Disk usage
    - Process-level resource consumption
  - WindowMonitor: Tracks window-level changes.
    - Active window changes
    - Window open/close events
    - Application/window relationships
- Provision of multiple stores:
  - File: store logs to files [Done]
  - Database
