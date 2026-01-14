# YouTube Video Downloader

A powerful, standalone command-line utility for downloading YouTube videos in the best available quality with audio. Built with Go for maximum performance and portability.

## 🎯 Features

- **Batch Download Support** - Download multiple videos from a list
- **Custom Filename Support** - Specify custom names or use video titles automatically
- **Best Quality Selection** - Automatically selects the best quality format with audio
- **Interactive Mode** - Guides you through the process when files are missing
- **Detailed Progress Feedback** - Real-time status updates for every step
- **Unicode Support** - Handles international characters in filenames
- **Standalone Executable** - No dependencies, no installation required
- **Cross-Platform Ready** - Works on any Windows system

## 📋 Table of Contents

- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
  - [Batch Mode](#batch-mode)
  - [Interactive Mode](#interactive-mode)
  - [Command Line Mode](#command-line-mode)
- [Input File Format](#input-file-format)
- [Examples](#examples)
- [How It Works](#how-it-works)
- [Troubleshooting](#troubleshooting)
- [Technical Details](#technical-details)

## 💻 Requirements

- Windows operating system (Windows 7 or later)
- Active internet connection
- Sufficient disk space for video downloads

**No additional software required!** The executable is completely standalone.

## 📥 Installation

1. Download `youtube-downloader.exe` to any folder
2. That's it! No installation needed.

## 🚀 Usage

The application supports three different modes of operation:

### 1. Batch Mode (Recommended for Multiple Videos)

Download multiple videos from a list in `input.txt`:

```bash
youtube-downloader.exe
```

**Prerequisites:**
- Create a file named `input.txt` in the same folder as the executable
- Add video IDs (one per line) in the format described below

**What happens:**
1. Reads all video IDs from `input.txt`
2. Downloads each video sequentially
3. Shows detailed progress for each video
4. Provides a summary at the end

### 2. Interactive Mode (File Missing)

If `input.txt` doesn't exist, the program enters interactive mode:

```bash
youtube-downloader.exe
```

**You'll see a menu:**
```
⚠️  input.txt file not found!

Please choose an option:
  1. Enter a YouTube URL to download a single video
  2. Create input.txt file with video IDs
  3. Exit
```

**Option 1: Single Video Download**
- Enter the full YouTube URL
- Optionally specify a custom filename
- Download starts immediately

**Option 2: Create input.txt Interactively**
- Enter video IDs one by one
- Specify custom filenames using the `|` separator
- Choose to download immediately or later

### 3. Command Line Mode (Quick Single Download)

Download a single video directly:

```bash
youtube-downloader.exe -url "https://www.youtube.com/watch?v=VIDEO_ID"
```

**Example:**
```bash
youtube-downloader.exe -url "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
```

## 📝 Input File Format

The `input.txt` file supports two formats per line:

### Format 1: Video ID Only (Uses YouTube Title)
```
VIDEO_ID
```

**Example:**
```
dQw4w9WgXcQ
9bZkp7q19f0
jNQXAC9IVRw
```

**Result:** Videos are saved with their YouTube titles as filenames.

### Format 2: Video ID with Custom Filename
```
VIDEO_ID|CUSTOM_FILENAME
```

**Example:**
```
dQw4w9WgXcQ|Never_Gonna_Give_You_Up
9bZkp7q19f0|PSY_Gangnam_Style
jNQXAC9IVRw|Me_at_the_zoo
```

**Result:** Videos are saved with your specified filenames.

### Format Rules

- One video per line
- Video ID is the part after `watch?v=` in the YouTube URL
- Use `|` (pipe) character to separate video ID from custom filename
- Custom filenames automatically get `.mp4` extension if not provided
- Empty lines are ignored
- Leading/trailing spaces are automatically trimmed

### Complete Example

```
# input.txt

dQw4w9WgXcQ|Rick_Astley_Classic
9bZkp7q19f0

jNQXAC9IVRw|First_YouTube_Video
G_4t6D7X-to|Astrology_Tutorial
```

## 📚 Examples

### Example 1: Basic Batch Download

**input.txt:**
```
dQw4w9WgXcQ
9bZkp7q19f0
jNQXAC9IVRw
```

**Command:**
```bash
youtube-downloader.exe
```

**Result:**
```
Rick Astley - Never Gonna Give You Up.mp4
PSY - Gangnam Style.mp4
Me at the zoo.mp4
```
(Files named using YouTube video titles)

### Example 2: Custom Filenames

**input.txt:**
```
dQw4w9WgXcQ|My_Favorite_Song
9bZkp7q19f0|Gangnam_Style_Official
jNQXAC9IVRw|First_Ever_YouTube_Video
```

**Command:**
```bash
youtube-downloader.exe
```

**Result:**
```
My_Favorite_Song.mp4
Gangnam_Style_Official.mp4
First_Ever_YouTube_Video.mp4
```

### Example 3: Mixed Format

**input.txt:**
```
dQw4w9WgXcQ|Rick_Roll
9bZkp7q19f0
jNQXAC9IVRw|Zoo_Video
```

**Result:**
```
Rick_Roll.mp4
PSY - Gangnam Style.mp4
Zoo_Video.mp4
```
(Second file uses YouTube title, others use custom names)

### Example 4: Interactive Single Download

**Command:**
```bash
youtube-downloader.exe
```

**Interactive Session:**
```
⚠️  input.txt file not found!

Please choose an option:
  1. Enter a YouTube URL to download a single video
  2. Create input.txt file with video IDs
  3. Exit

Enter your choice (1-3): 1

📹 Single Video Download
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Enter the YouTube URL: https://www.youtube.com/watch?v=dQw4w9WgXcQ

Do you want to specify a custom filename? (leave blank to use video title)
Custom filename (optional): My_Video

[Download proceeds...]
```

### Example 5: Command Line Quick Download

**Command:**
```bash
youtube-downloader.exe -url "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
```

**Result:**
```
Rick Astley - Never Gonna Give You Up (Official Video).mp4
```

## 🔧 How It Works

### Download Process

For each video, the program:

1. **Initializes** - Creates YouTube client connection
2. **Fetches Metadata** - Retrieves video title, author, duration
3. **Determines Filename**:
   - Uses custom filename if provided
   - Otherwise, uses sanitized YouTube title
4. **Selects Format** - Chooses best quality format with audio
5. **Establishes Stream** - Opens download connection
6. **Downloads** - Streams video data to file with progress updates
7. **Completes** - Reports file size and location

### Filename Sanitization

When using YouTube titles as filenames, the program:

- Removes invalid characters: `< > : " / \ | ? *`
- Replaces them with underscores
- Collapses multiple spaces into single spaces
- Removes trailing dots and spaces
- Limits filename length to 200 characters
- Preserves Unicode characters (supports international titles)

### Quality Selection

The program automatically:

- Filters for formats that include audio
- Selects the best available quality
- Prioritizes formats with both video and audio streams
- Downloads as MP4 format

## 🐛 Troubleshooting

### Problem: "input.txt file not found"

**Solution:**
- Create `input.txt` in the same folder as the executable, OR
- Choose option 2 from the interactive menu to create it, OR
- Use command line mode with `-url` parameter

### Problem: "Error getting video info"

**Possible Causes:**
- Invalid video ID
- Video is private or deleted
- Internet connection issue
- Video is region-restricted

**Solution:**
- Verify the video ID is correct
- Check if the video exists and is public
- Test your internet connection
- Try a different video

### Problem: "No formats with audio available"

**Possible Causes:**
- Video has restricted access
- Regional restrictions
- YouTube API changes

**Solution:**
- Try a different video
- Check if the video plays normally in your browser
- Ensure you're not downloading age-restricted content

### Problem: Download fails partway through

**Possible Causes:**
- Internet connection interrupted
- Insufficient disk space
- Antivirus software blocking

**Solution:**
- Check available disk space
- Verify internet connection stability
- Temporarily disable antivirus (if safe to do so)
- Try downloading again

### Problem: File exists but won't play

**Possible Causes:**
- Download was interrupted
- Corrupted data

**Solution:**
- Delete the file and try downloading again
- Check file size - if it's very small (< 1MB), download failed
- Try a different video player

## 🔬 Technical Details

### Built With

- **Language:** Go (Golang)
- **YouTube Library:** github.com/kkdai/youtube/v2
- **Binary Size:** ~19 MB (fully self-contained)
- **Architecture:** 64-bit Windows executable

### Features Implementation

**Batch Processing:**
- Sequential download to avoid rate limiting
- Error handling with continue-on-failure
- Success/failure tracking and summary

**Interactive Input:**
- Buffered reading for multi-line input
- Input validation and sanitization
- User-friendly prompts and error messages

**Filename Handling:**
- Regex-based sanitization
- Unicode support via Go's native string handling
- Automatic extension detection and addition

**Progress Feedback:**
- Step-by-step status updates
- File size reporting in megabytes
- Download summary statistics
- Error reporting with context

### Performance

- **Download Speed:** Limited by your internet connection and YouTube's servers
- **Memory Usage:** Low (~50-100 MB during operation)
- **Concurrent Downloads:** Sequential (one at a time to avoid issues)
- **Retry Logic:** Manual (user can re-run for failed downloads)

### Security Notes

- No telemetry or data collection
- No network connections except to YouTube
- No file modifications outside download directory
- All downloads are user-initiated

## 📄 File Structure

```
youtube-downloader/
├── youtube-downloader.exe    # Main executable (19 MB)
├── input.txt                 # Video list (created by user)
├── README.md                 # This file
├── *.mp4                     # Downloaded videos
└── refresh_icon_cache.bat    # Optional: Icon cache refresh utility
```

## 🎓 Tips and Best Practices

1. **Organize Your Downloads:**
   - Create separate folders for different topics
   - Use meaningful custom filenames
   - Group related videos in the same input.txt

2. **Efficient Batch Downloading:**
   - Prepare your input.txt with all videos first
   - Run overnight for large lists
   - Check the summary to see if any failed

3. **Custom Filenames:**
   - Use descriptive names for easier organization
   - Include dates or categories (e.g., `2026-01-14_Tutorial`)
   - Avoid special characters even though they're sanitized

4. **Managing Large Lists:**
   - Split very large lists into multiple input files
   - Download in batches to avoid connection issues
   - Keep successful downloads and remove their IDs from input.txt

5. **Troubleshooting Downloads:**
   - Start with a test video to verify everything works
   - If one video fails, the others will continue
   - Check the summary to identify failed downloads

## ⚖️ Legal Notice

This tool is for downloading videos you have permission to download. Respect content creators' rights and YouTube's Terms of Service. Only download videos that you:

- Created yourself
- Have explicit permission to download
- Are in the public domain
- Are licensed for download and reuse

## 📞 Support

For issues, questions, or suggestions:

1. Check the Troubleshooting section above
2. Verify your input file format is correct
3. Test with a known-working video ID
4. Ensure you have the latest version

## 🎉 Version History

**Version 1.0.0** (Current)
- Initial release
- Batch download support
- Interactive mode
- Custom filename support
- Automatic title-based naming
- Unicode support
- Detailed progress feedback
- Download summary statistics

---

**Made with ❤️ using Go | Standalone | No Installation Required**
