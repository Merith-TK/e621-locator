# E621 Locator

A Go-based tool to hash local images, query the e621 booru API for matches, and store metadata in a local SQLite database.

## Features

- 🔍 Calculate MD5 hashes of local images
- 🌐 Query e621 API by file hash
- 💾 Store metadata in SQLite database
- 🏷️ Save tags, sources, parent/child relationships, and pool memberships
- 📁 Organize matched images in a dedicated folder
- 🔒 Dry-run mode for safe testing

## Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/Merith-TK/e621-locator.git
   cd e621-locator
   ```

2. **Configure your API key**
   - Copy `.env.example` to `.env`
   - Get your e621 API credentials from https://e621.net/users/home
   - Edit `.env` and set your credentials:
     ```
     E621API=your_username:your_api_key_here
     ```

3. **Build the project**
   ```bash
   go build -o e621search.exe ./cmd/e621search
   ```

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

Or drag and drop a folder onto the exe in Windows!

### Options

- `--dry-run` or `-n`: Don't move files or write to database, just report what would be done
- `--srv`: Start web GUI (not yet implemented)

### Example

```bash
# Create an import folder
mkdir import

# Copy your images to the import folder
cp /path/to/images/* import/

# Run the tool
e621search

# Or test first with dry-run
e621search --dry-run
```

## How It Works

1. **Scanning**: The tool scans the import folder for image files
2. **Hashing**: Calculates MD5 hash for each image
3. **Querying**: Searches e621 API using the hash
4. **Storing**: If found:
   - Saves metadata to `.e621search.sql` database
   - Moves image to `.e621search/` folder with hash-based filename
   - Stores tags, sources, parent/child relationships, and pools

## Database Structure

The SQLite database stores:
- **Posts**: Basic post information (ID, rating, score, etc.)
- **Tags**: Categorized tags (general, artist, copyright, character, species, meta, lore)
- **Sources**: Source URLs
- **Pools**: Pool memberships
- **Relationships**: Parent/child post relationships

## File Organization

```
project/
├── .e621search.sql        # SQLite database
├── .e621search/           # Matched images (stored by MD5 hash)
│   ├── abc123def456.jpg
│   └── ...
└── import/                # Place images here to process
    └── ...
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
