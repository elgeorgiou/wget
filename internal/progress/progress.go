// Package progress provides the progress bar line shown while a file downloads.
//
// Render builds one line with the downloaded and total size, a 48-character
// bar, the percentage, the current speed and the remaining time, for example
// " 55.05 KiB / 55.05 KiB [====...] 100.00% 1.24 MiB/s 0s". Sizes and speed
// are shown in KiB below 1 MiB and in MiB otherwise, always with two decimals.
//
// Render only returns the text. The caller writes it with a leading \r so the
// line is rewritten in place. Unknown sizes (total <= 0), zero elapsed time
// and downloaded > total are handled without panics, Inf or NaN.
package progress

import (
	"fmt"
	"strings"
	"time"
)

const (
	barWidth = 48
	kib      = 1024
	mib      = 1024 * 1024
)

// Render returns a formatted progress bar line for the given download state.
//
// The line looks like " 55.05 KiB / 55.05 KiB [====...] 100.00% 1.24 MiB/s 0s".
// Sizes are shown in KiB when total is below 1 MiB and in MiB otherwise, and
// the speed in KiB/s below 1 MiB/s and in MiB/s otherwise. When total is
// unknown, only the downloaded size and the speed are shown. The remaining
// time is "--" while the speed is still unknown. The caller writes the line
// with a leading \r so it is rewritten in place.
//
// Parameters:
//   - downloaded: The number of bytes downloaded so far.
//   - total: The total size in bytes, or 0 or less when it is unknown.
//   - elapsed: The time since the download started.
//
// Returns:
//   - The formatted progress line, without a trailing newline.
func Render(downloaded, total int64, elapsed time.Duration) string {
	if downloaded < 0 {
		downloaded = 0
	}

	// 1. Speed: KiB/s below 1 MiB/s, MiB/s above.
	var bytesPerSecond float64
	if elapsed > 0 {
		bytesPerSecond = float64(downloaded) / elapsed.Seconds()
	}
	var speed string
	if bytesPerSecond < mib {
		speed = fmt.Sprintf("%.2f KiB/s", bytesPerSecond/kib)
	} else {
		speed = fmt.Sprintf("%.2f MiB/s", bytesPerSecond/mib)
	}

	// 2. Unknown total size: only the downloaded size and the speed.
	if total <= 0 {
		if downloaded < mib {
			return fmt.Sprintf(" %.2f KiB %s", float64(downloaded)/kib, speed)
		}
		return fmt.Sprintf(" %.2f MiB %s", float64(downloaded)/mib, speed)
	}
	if downloaded > total {
		downloaded = total
	}

	// 3. Sizes: KiB when the file is below 1 MiB, MiB above.
	unit := "KiB"
	unitBytes := float64(kib)
	if total >= mib {
		unit = "MiB"
		unitBytes = mib
	}
	downloadedSize := float64(downloaded) / unitBytes
	totalSize := float64(total) / unitBytes

	// 4. Percentage and bar.
	percentage := float64(downloaded) / float64(total) * 100
	filled := int(percentage / 100 * barWidth)
	bar := strings.Repeat("=", filled) + strings.Repeat(" ", barWidth-filled)

	// 5. Remaining time: "--" while the speed is unknown.
	eta := "--"
	if bytesPerSecond > 0 {
		secondsLeft := int64(float64(total-downloaded) / bytesPerSecond)
		minutes := secondsLeft / 60
		seconds := secondsLeft % 60
		if minutes == 0 {
			eta = fmt.Sprintf("%ds", seconds)
		} else {
			eta = fmt.Sprintf("%dm %ds", minutes, seconds)
		}
	}

	return fmt.Sprintf(" %.2f %s / %.2f %s [%s] %.2f%% %s %s",
		downloadedSize, unit, totalSize, unit, bar, percentage, speed, eta)
}
