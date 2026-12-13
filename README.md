# SteamFlush

SteamFlush is a lightweight, high-performance utility designed to identify and remove orphan shadercache folders from your Steam libraries. Primarily targeted at **Steam Deck** users and Linux gaming enthusiasts, it helps reclaim significant disk space by cleaning up leftover cache files from uninstalled games.

![Main window listing orphan shader caches with their size](screenshots/main_window.png)

## Screenshots

| Cleaning history | Nothing left to clean |
| --- | --- |
| ![History of past cleanups and the total space recovered](screenshots/clean_history.png) | ![Message shown when no orphan folder is found](screenshots/system_clean.png) |

## Features

- **Automated Scanning:** Quickly identifies orphan shadercache directories.
- **Mass Deletion:** Deletes every listed folder at once, after confirmation.
- **Steam Integration:** Fetches game names from the Steam Store API to provide context for the files you are deleting.
- **Safe Operations:** Implements strict path validation to prevent path traversal and accidental system file deletion.
- **Modern UI:** Built with Svelte 5 for a responsive, clean, and intuitive interface.

## Technical Stack

- **Backend:** Go (Wails framework)
- **Frontend:** Svelte 5 (TypeScript)
- **Styling:** CSS
- **API:** Steam Store API

## Installation

### Prerequisites
- Go 1.25+
- [Wails](https://wails.io/) installed (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- Node.js & npm/pnpm
- GTK 3 and WebKitGTK 4.1 development packages (on Debian and Ubuntu: `sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev`)

### Build
1. Clone the repository:
   ```bash
   git clone https://github.com/HeavyStudio/steamflush.git
   cd steamflush
   ```

2. Install frontend dependencies:
    ```bash
    cd frontend
    npm install
    ```

3. Build the application:
    ```bash
    # From the project root
    wails build
    ```

## Steam Deck Optimization

SteamFlush is designed to work seamlessly on the Steam Deck, both in Desktop Mode and as a "Non-Steam Game".

#### Desktop Mode

The interface is optimized for touch and trackpad interaction with 40px+ clickable targets. Use the trackpad as a mouse to navigate and click.

#### Steam Gaming Mode (Non-Steam Game)

To use SteamFlush directly from your Game Library, we recommend adding it as a "Non-Steam Game" and configure **Steam Input**:

1. **Add to Library:** In Desktop Mode, right-click the compiled `steamflush` binary and "Add to Steam".
2. **Configure Controller Layout:**
    * Open Steam, go to the application properties, and edit the **Controller Layout**.
    * **Recommended Mapping:**
        * **D-Pad:** Map to `Tab` (Forward focus) and `Shift+Tab` (backward focus).
        * **A Button:** Map to `Enter` (Click/Confirm).
        * **B Button:** Map to `Escape` (Cancel/Close).
    * This allows you to navigate the application entirely using the physical controls of the Steam Deck.

## Security & Reliability

* **Sandboxing:** Path operations are strictly restricted to the shadercache directories of your Steam libraries.
* **Error Handling:** During a mass deletion, a folder that cannot be removed does not stop the others.
* **Local Cache:** Game names are cached on disk to limit requests to Steam.

## Known Limitations

* Games in a library that cannot be read, such as a removed SD card, are considered installed, based on the list kept by Steam.
* The Flatpak version can only read additional libraries located under `/run/media`, `/media` or `/mnt`.
* Offline, or when Steam limits requests, games whose name is not cached yet are listed as "Unknown Game". This may include caches of non-Steam games added to your library.

## License

This project is licensed under the **GNU General Public License v3.0 (GPL-3.0)**. See the [LICENCE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please follow the standard workflow:

1. Fork the repo.
2. Create a feature branch.
3. Commit your changes.
4. Open a Pull Request.
