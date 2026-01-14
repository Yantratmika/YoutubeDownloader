package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/kkdai/youtube/v2"
)

// VideoEntry represents a video to download with optional custom filename
type VideoEntry struct {
	VideoID        string
	CustomFilename string // empty if not specified
}

func main() {
	// Define command-line flags
	downloadURL := flag.String("url", "", "YouTube URL to download")
	flag.Parse()

	// If URL is provided, download the video
	if *downloadURL != "" {
		fmt.Println("========================================")
		fmt.Println("YouTube Video Downloader - Single Mode")
		fmt.Println("========================================")
		downloadYouTubeVideo(*downloadURL, "", 1, 1)
		return
	}

	// Check if input.txt exists
	if _, err := os.Stat("input.txt"); os.IsNotExist(err) {
		handleMissingInputFile()
		return
	}

	// Otherwise, read video IDs from input.txt and download them
	downloadFromFile()
}

// handleMissingInputFile handles the case when input.txt is missing
func handleMissingInputFile() {
	fmt.Println("============================================")
	fmt.Println("YouTube Video Downloader")
	fmt.Println("============================================")
	fmt.Println()
	fmt.Println("⚠️  input.txt file not found!")
	fmt.Println()
	fmt.Println("Please choose an option:")
	fmt.Println("  1. Enter a YouTube URL to download a single video")
	fmt.Println("  2. Create input.txt file with video IDs")
	fmt.Println("  3. Exit")
	fmt.Println()
	fmt.Print("Enter your choice (1-3): ")

	var choice string
	fmt.Scanln(&choice)
	fmt.Println()

	switch choice {
	case "1":
		handleSingleURLInput()
	case "2":
		handleCreateInputFile()
	case "3":
		fmt.Println("👋 Goodbye!")
		return
	default:
		fmt.Println("❌ Invalid choice. Exiting.")
		return
	}
}

// handleSingleURLInput prompts user to enter a single YouTube URL
func handleSingleURLInput() {
	fmt.Println("📹 Single Video Download")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
	fmt.Println("Enter the YouTube URL (e.g., https://www.youtube.com/watch?v=VIDEO_ID)")
	fmt.Print("URL: ")

	reader := bufio.NewReader(os.Stdin)
	url, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("❌ Error reading input: %v\n", err)
		return
	}

	url = strings.TrimSpace(url)
	if url == "" {
		fmt.Println("❌ No URL provided. Exiting.")
		return
	}

	// Validate URL format
	if !strings.Contains(url, "youtube.com") && !strings.Contains(url, "youtu.be") {
		fmt.Println("❌ Invalid YouTube URL. Please provide a valid YouTube link.")
		return
	}

	fmt.Println()
	fmt.Println("Do you want to specify a custom filename? (leave blank to use video title)")
	fmt.Print("Custom filename (optional): ")

	customFilename, _ := reader.ReadString('\n')
	customFilename = strings.TrimSpace(customFilename)

	if customFilename != "" && !strings.HasSuffix(strings.ToLower(customFilename), ".mp4") {
		customFilename += ".mp4"
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("Starting Download")
	fmt.Println("========================================")
	fmt.Println()

	downloadYouTubeVideo(url, customFilename, 1, 1)
}

// handleCreateInputFile helps user create an input.txt file
func handleCreateInputFile() {
	fmt.Println("📝 Create input.txt File")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
	fmt.Println("Enter video IDs (one per line).")
	fmt.Println("Format: VIDEO_ID or VIDEO_ID|CUSTOM_FILENAME")
	fmt.Println("Examples:")
	fmt.Println("  dQw4w9WgXcQ")
	fmt.Println("  dQw4w9WgXcQ|My_Custom_Name")
	fmt.Println()
	fmt.Println("Enter a blank line when finished.")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	var lines []string
	lineCount := 0

	for {
		lineCount++
		fmt.Printf("Line %d: ", lineCount)
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("❌ Error reading input: %v\n", err)
			return
		}

		line = strings.TrimSpace(line)

		// Empty line means we're done
		if line == "" {
			break
		}

		lines = append(lines, line)
	}

	if len(lines) == 0 {
		fmt.Println("⚠️  No video IDs entered. Exiting.")
		return
	}

	// Create input.txt file
	content := strings.Join(lines, "\n") + "\n"
	err := os.WriteFile("input.txt", []byte(content), 0644)
	if err != nil {
		fmt.Printf("❌ Error creating input.txt: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Printf("✅ Created input.txt with %d video(s)\n", len(lines))
	fmt.Println()
	fmt.Println("Do you want to start downloading now? (y/n)")
	fmt.Print("Choice: ")

	var choice string
	fmt.Scanln(&choice)
	choice = strings.ToLower(strings.TrimSpace(choice))

	if choice == "y" || choice == "yes" {
		fmt.Println()
		downloadFromFile()
	} else {
		fmt.Println()
		fmt.Println("📝 input.txt has been created. Run the program again to download.")
	}
}

// downloadFromFile reads video IDs from input.txt and downloads each video
func downloadFromFile() {
	fmt.Println("============================================")
	fmt.Println("YouTube Video Downloader - Batch Mode")
	fmt.Println("============================================")
	fmt.Println()

	// Open the input file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("❌ Error opening input.txt: %v", err)
	}
	defer file.Close()

	// Read all video entries
	var videoEntries []VideoEntry
	scanner := bufio.NewScanner(file)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines
		if len(line) == 0 {
			continue
		}

		// Parse the line: VIDEO_ID|CUSTOM_FILENAME (optional)
		parts := strings.SplitN(line, "|", 2)
		videoID := strings.TrimSpace(parts[0])

		if videoID == "" {
			fmt.Printf("⚠️  Line %d: Skipping empty video ID\n", lineNum)
			continue
		}

		entry := VideoEntry{
			VideoID: videoID,
		}

		// If custom filename is provided
		if len(parts) > 1 {
			customFilename := strings.TrimSpace(parts[1])
			if customFilename != "" {
				// Add .mp4 extension if not present
				if !strings.HasSuffix(strings.ToLower(customFilename), ".mp4") {
					customFilename += ".mp4"
				}
				entry.CustomFilename = customFilename
				fmt.Printf("📝 Line %d: Video ID '%s' → Custom filename: %s\n", lineNum, videoID, customFilename)
			}
		}

		videoEntries = append(videoEntries, entry)
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("❌ Error reading input.txt: %v", err)
	}

	totalVideos := len(videoEntries)
	if totalVideos == 0 {
		fmt.Println("⚠️  No video IDs found in input.txt")
		return
	}

	fmt.Printf("\n📋 Found %d video(s) to download\n", totalVideos)
	fmt.Println()

	successCount := 0
	failCount := 0

	// Download each video
	for i, entry := range videoEntries {
		url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", entry.VideoID)
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("📹 Video %d of %d\n", i+1, totalVideos)
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

		success := downloadYouTubeVideo(url, entry.CustomFilename, i+1, totalVideos)
		if success {
			successCount++
		} else {
			failCount++
		}
		fmt.Println()
	}

	// Summary
	fmt.Println("============================================")
	fmt.Println("📊 Download Summary")
	fmt.Println("============================================")
	fmt.Printf("✅ Successful: %d\n", successCount)
	fmt.Printf("❌ Failed: %d\n", failCount)
	fmt.Printf("📝 Total: %d\n", totalVideos)
	fmt.Println("============================================")
}

// sanitizeFilename removes or replaces characters that are invalid in filenames
func sanitizeFilename(name string) string {
	// Replace invalid characters with underscore
	invalidChars := regexp.MustCompile(`[<>:"/\\|?*]`)
	sanitized := invalidChars.ReplaceAllString(name, "_")

	// Replace multiple spaces with single space
	sanitized = regexp.MustCompile(`\s+`).ReplaceAllString(sanitized, " ")

	// Trim spaces from beginning and end
	sanitized = strings.TrimSpace(sanitized)

	// Limit filename length (keeping room for extension)
	maxLength := 200
	if len(sanitized) > maxLength {
		sanitized = sanitized[:maxLength]
	}

	// Remove trailing dots and spaces (Windows doesn't like them)
	sanitized = strings.TrimRight(sanitized, ". ")

	return sanitized
}

// downloadYouTubeVideo downloads a video from the given YouTube URL
func downloadYouTubeVideo(url string, customFilename string, current, total int) bool {
	fmt.Printf("🔗 URL: %s\n", url)
	fmt.Println()

	fmt.Println("⏳ Initializing YouTube client...")
	client := youtube.Client{}

	// Get video info
	fmt.Println("📡 Fetching video information...")
	video, err := client.GetVideo(url)
	if err != nil {
		fmt.Printf("❌ Error getting video info: %v\n", err)
		return false
	}

	fmt.Println()
	fmt.Println("ℹ️  Video Information:")
	fmt.Printf("   📺 Title: %s\n", video.Title)
	fmt.Printf("   👤 Author: %s\n", video.Author)
	fmt.Printf("   ⏱️  Duration: %v\n", video.Duration)
	fmt.Println()

	// Determine filename
	var filename string
	if customFilename != "" {
		filename = customFilename
		fmt.Printf("📝 Using custom filename: %s\n", filename)
	} else {
		sanitizedTitle := sanitizeFilename(video.Title)
		filename = fmt.Sprintf("%s.mp4", sanitizedTitle)
		fmt.Printf("📝 Using video title as filename: %s\n", filename)
	}
	fmt.Println()

	// Get the best quality format
	fmt.Println("🔍 Searching for best quality format with audio...")
	formats := video.Formats.WithAudioChannels()
	if len(formats) == 0 {
		fmt.Println("❌ No formats with audio available")
		return false
	}
	fmt.Printf("✅ Found %d format(s) with audio\n", len(formats))
	fmt.Printf("📊 Selected format: %s\n", formats[0].QualityLabel)
	fmt.Println()

	// Get the stream
	fmt.Println("🌐 Establishing connection to download stream...")
	stream, _, err := client.GetStream(video, &formats[0])
	if err != nil {
		fmt.Printf("❌ Error getting stream: %v\n", err)
		return false
	}
	defer stream.Close()
	fmt.Println("✅ Connection established")
	fmt.Println()

	// Create output file
	fmt.Printf("📁 Creating file: %s\n", filename)
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("❌ Error creating file: %v\n", err)
		return false
	}
	defer file.Close()

	// Download the video
	fmt.Println("⬇️  Downloading video...")
	fmt.Println("   (This may take a while depending on video size and internet speed)")
	bytesWritten, err := io.Copy(file, stream)
	if err != nil {
		fmt.Printf("❌ Error downloading video: %v\n", err)
		return false
	}

	// Convert bytes to MB
	sizeMB := float64(bytesWritten) / (1024 * 1024)

	fmt.Println()
	fmt.Println("✅ Download completed successfully!")
	fmt.Printf("💾 File size: %.2f MB\n", sizeMB)
	fmt.Printf("📂 Saved as: %s\n", filename)

	return true
}

