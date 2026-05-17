# E621 Locator

A Go-based tool to hash local images, match them against the e621 public database dumps, and browse the results via a local web UI. No API key required.

## Features

- No e621 API key required — works entirely from public database exports
- MD5-based image matching against a local SQLite cache
- Stores matched post metadata (tags, sources, pools, relationships)
- Organizes matched images into a dedicated folder
- Built-in web UI for browsing and searching your matched collection
- Dry-run mode for safe testing
- Cross-platform data directories (Windows AppData, XDG on Linux, macOS)

## Setup

1. **Clone and build**
   ```bash
   git clone https://github.com/Merith-TK/e621-locator.git
   cd e621-locator
   go build -o e621search.exe ./cmd/e621search
   ```

2. **Download database dumps**

   Go to https://e621.net/db_export/ and download the following files for today's date (format: `YYYY-MM-DD`):
   - `posts-YYYY-MM-DD.csv.gz` (required)
   - `tags-YYYY-MM-DD.csv.gz` (required)
   - `tag_aliases-YYYY-MM-DD.csv.gz` (optional)
   - `tag_implications-YYYY-MM-DD.csv.gz` (optional)
   - `pools-YYYY-MM-DD.csv.gz` (optional)

   Place the downloaded `.gz` files in either your **Downloads folder** (they will be detected automatically) or the dumps directory shown by:
   ```bash
   e621search --show-paths
   ```

3. **Build the cache**
   ```bash
   e621search --update-cache
   ```
   This only needs to be done once (or when you want to refresh to a newer dump).

## Usage

### Basic Usage

Process images from the default `./import` folder:
```bash
e621search
```

Process images from a specific folder:
```bash
e621search C:\path\to\images
```

On Windows you can also drag and drop a folder onto the exe.

### Start the Web UI

```bash
e621search --srv
```

Then open http://localhost:3080 in your browser. Use `--addr` to change the listen address:
```bash
e621search --srv --addr :8080
```

### All Options

| Flag | Description |
|------|-------------|
| `--dry-run`, `-n` | Report matches without moving files or writing to the database |
| `--copy-files` | Copy files instead of moving them |
| `--update-cache` | Rebuild the local cache from CSV dump files |
| `--show-paths` | Print the paths used for data storage |
| `--srv` | Start the web UI server |
| `--addr <addr>` | Web server listen address (default: `:3080`) |

### Example Workflow

```bash
# 1. Build the cache from downloaded dumps
e621search --update-cache

# 2. Test what would be matched (no changes made)
e621search --dry-run

# 3. Run the actual import
e621search

# 4. Browse results
e621search --srv
```

## How It Works

1. **Cache**: On first run (or after `--update-cache`), the downloaded e621 CSV dumps are imported into a local SQLite cache database stored in your user data directory.
2. **Hashing**: Each image in the import folder is MD5-hashed.
3. **Matching**: The hash is looked up in the local cache — no network requests needed.
4. **Storing**: Matched images are moved to the image store and their metadata (tags, sources, pools, relationships) is saved to a local database.
5. **Browsing**: The `--srv` flag launches a web UI to search and browse the matched collection.

## Data Locations

Run `e621search --show-paths` to see exact paths for your OS.

| Platform | User Data Directory |
|----------|-------------------|
| Windows | `%APPDATA%\e621search\` |
| Linux | `$XDG_DATA_HOME/e621search/` (or `~/.local/share/e621search/`) |
| macOS | `~/Library/Application Support/e621search/` |

The local database and image store are written to the current working directory:

```
./
├── .e621search.sql    # matched post metadata
└── .e621search/       # matched images (named by MD5 hash)
```
```

## Rate Limiting

The tool implements rate limiting (1 request/second by default) to respect e621's API limits.

## TODO

- [ ] Web GUI for browsing indexed images
- [ ] Manual metadata entry for unmatched images
- [ ] Batch processing improvements
- [ ] Progress bar
- [ ] Statistics and reporting

## License

MIT License - See LICENSE file for details

## Notes

- e621 API documentation: https://e621.net/help/api
- Requires a valid e621 account and API key
- Respects e621's rate limits and API usage guidelines
