package ffmpeg

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

/* ---------------- 时间文本 ---------------- */

// ParseClock 把 "12.5" / "1:02" / "1:02:03.5" 解析成秒；不合法返回 false。
func ParseClock(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "：", ":")
	s = strings.ReplaceAll(s, "。", ".")
	if s == "" {
		return 0, false
	}
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, false
	}
	total := 0.0
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			return 0, false
		}
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || v < 0 {
			return 0, false
		}
		if i < len(parts)-1 && v != float64(int64(v)) {
			return 0, false
		}
		total = total*60 + v
	}
	return total, true
}

// FmtClock 秒 → "hh:mm:ss.mmm"
func FmtClock(t float64) string {
	if t < 0 {
		t = 0
	}
	ms := int64(t*1000 + 0.5)
	h := ms / 3600000
	ms %= 3600000
	m := ms / 60000
	ms %= 60000
	s := ms / 1000
	ms %= 1000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}

/* ---------------- 视频 ---------------- */

// TrimArgs 截取 [start,end] 区间。reencode=false 走无损复制（按关键帧切），true 精确重编码。
func TrimArgs(in, out string, start, end float64, reencode bool) []string {
	dur := end - start
	if dur <= 0 {
		dur = 0.05
	}
	args := []string{"-ss", fmt.Sprintf("%.3f", start), "-i", in, "-t", fmt.Sprintf("%.3f", dur)}
	if reencode {
		args = append(args, "-c:v", "libx264", "-preset", "medium", "-crf", "18", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "160k", "-movflags", "+faststart")
	} else {
		args = append(args, "-map", "0", "-c", "copy", "-avoid_negative_ts", "make_zero")
	}
	return append(args, out)
}

// CompressArgs 重编码压缩。maxH>0 时按高度等比缩放（宽自动取偶数）。
func CompressArgs(in, out string, crf, maxH int) []string {
	args := []string{"-i", in, "-c:v", "libx264", "-preset", "medium", "-crf", itoa(crf), "-pix_fmt", "yuv420p"}
	if maxH > 0 {
		args = append(args, "-vf", fmt.Sprintf("scale=-2:%d", maxH))
	}
	args = append(args, "-c:a", "aac", "-b:a", "128k", "-movflags", "+faststart", out)
	return args
}

// ConvertVideoArgs 视频格式转换（重编码统一为 H.264；WebM 走 VP9+Opus）。
func ConvertVideoArgs(in, out, target string) []string {
	switch target {
	case "webm":
		return []string{"-i", in, "-c:v", "libvpx-vp9", "-b:v", "0", "-crf", "32", "-row-mt", "1",
			"-deadline", "good", "-cpu-used", "4", "-c:a", "libopus", "-b:a", "128k", out}
	case "ts":
		return []string{"-i", in, "-c:v", "libx264", "-preset", "medium", "-crf", "20", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "160k", "-f", "mpegts", out}
	default: // mp4 / mkv / mov
		args := []string{"-i", in, "-c:v", "libx264", "-preset", "medium", "-crf", "20", "-pix_fmt", "yuv420p",
			"-c:a", "aac", "-b:a", "160k"}
		if target == "mp4" || target == "mov" {
			args = append(args, "-movflags", "+faststart")
		}
		return append(args, out)
	}
}

// ConcatList 生成 concat demuxer 用的列表文件内容（统一用 / 分隔，单引号转义）。
func ConcatList(paths []string) string {
	var b strings.Builder
	for _, p := range paths {
		s := filepath.ToSlash(p)
		s = strings.ReplaceAll(s, "'", `'\''`)
		fmt.Fprintf(&b, "file '%s'\n", s)
	}
	return b.String()
}

// ConcatCopyArgs 列表内文件参数一致时直接无损拼接。
func ConcatCopyArgs(listFile, out string) []string {
	args := []string{"-f", "concat", "-safe", "0", "-i", listFile, "-map", "0", "-c", "copy"}
	ext := strings.ToLower(filepath.Ext(out))
	if ext == ".mp4" || ext == ".mov" || ext == ".m4a" {
		args = append(args, "-movflags", "+faststart")
	}
	return append(args, out)
}

// NormalizeSegArgs 把一段视频统一成 w×h / fps / H.264 + AAC，缺音轨时补静音，供合并回退用。
func NormalizeSegArgs(in, out string, w, h, fps int, hasAudio bool, dur float64) []string {
	vf := fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:black,setsar=1,fps=%d", w, h, w, h, fps)
	args := []string{"-i", in}
	if !hasAudio {
		if dur <= 0 {
			dur = 1
		}
		args = append(args, "-f", "lavfi", "-t", fmt.Sprintf("%.3f", dur), "-i", "anullsrc=r=48000:cl=stereo")
	}
	args = append(args, "-map", "0:v:0")
	if hasAudio {
		args = append(args, "-map", "0:a:0")
	} else {
		args = append(args, "-map", "1:a:0", "-shortest")
	}
	args = append(args, "-vf", vf, "-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "160k", "-ar", "48000", "-ac", "2", "-movflags", "+faststart", out)
	return args
}

/* ---------------- 音频 ---------------- */

// AudioCopyExt 原样复制音轨时按编码选一个能装的封装扩展名。
func AudioCopyExt(acodec string) string {
	switch strings.ToLower(acodec) {
	case "aac", "alac":
		return "m4a"
	case "mp3":
		return "mp3"
	case "opus", "vorbis":
		return "ogg"
	case "flac":
		return "flac"
	case "ac3":
		return "ac3"
	case "pcm_s16le", "pcm_s24le", "pcm_s16be", "pcm_f32le", "pcm_u8":
		return "wav"
	default:
		return "mka"
	}
}

func audioEncArgs(target string, kbps int) []string {
	switch target {
	case "mp3":
		return []string{"-c:a", "libmp3lame", "-b:a", fmt.Sprintf("%dk", kbps)}
	case "flac":
		return []string{"-c:a", "flac"}
	case "wav":
		return []string{"-c:a", "pcm_s16le"}
	case "m4a":
		return []string{"-c:a", "aac", "-b:a", fmt.Sprintf("%dk", kbps)}
	case "ogg":
		return []string{"-c:a", "libvorbis", "-b:a", fmt.Sprintf("%dk", kbps)}
	default:
		return []string{"-c:a", "libmp3lame", "-b:a", "192k"}
	}
}

// AudioExtractArgs 提取音轨：mode = copy / mp3 / flac / wav。
func AudioExtractArgs(in, out, mode string) []string {
	args := []string{"-i", in, "-vn", "-map", "0:a:0"}
	switch mode {
	case "copy":
		return append(args, "-c:a", "copy", out)
	case "mp3":
		return append(args, "-c:a", "libmp3lame", "-b:a", "192k", out)
	case "flac":
		return append(args, "-c:a", "flac", out)
	default:
		return append(args, "-c:a", "pcm_s16le", out)
	}
}

// ToMP3Args 视频转 MP3。
func ToMP3Args(in, out string, kbps int) []string {
	return []string{"-i", in, "-vn", "-map", "0:a:0", "-c:a", "libmp3lame",
		"-b:a", fmt.Sprintf("%dk", kbps), out}
}

// AudioConcatArgs 多音频用 concat 滤镜重编码拼接（采样率/声道不一致也能拼）。
func AudioConcatArgs(files []string, out, target string, kbps int) []string {
	args := make([]string, 0, len(files)*2+8)
	for _, f := range files {
		args = append(args, "-i", f)
	}
	parts := make([]string, 0, len(files)+1)
	var ins strings.Builder
	for i := range files {
		parts = append(parts, fmt.Sprintf("[%d:a]aresample=48000,aformat=sample_rates=48000:channel_layouts=stereo[a%d]", i, i))
		fmt.Fprintf(&ins, "[a%d]", i)
	}
	parts = append(parts, fmt.Sprintf("%sconcat=n=%d:v=0:a=1[a]", ins.String(), len(files)))
	args = append(args, "-filter_complex", strings.Join(parts, ";"), "-map", "[a]", "-vn")
	args = append(args, audioEncArgs(target, kbps)...)
	return append(args, out)
}

// AConvertArgs 单个音频格式转换。target = mp3 / flac / wav / m4a / ogg。
func AConvertArgs(in, out, target string, kbps int) []string {
	args := []string{"-i", in, "-vn", "-map", "0:a:0"}
	args = append(args, audioEncArgs(target, kbps)...)
	return append(args, out)
}

/* ---------------- 图片 ---------------- */

// WebPArgs 用 ffmpeg 内置 libwebp 编码（quality 0-100 越高越好）。
func WebPArgs(in, out string, quality int) []string {
	return []string{"-i", in, "-frames:v", "1", "-c:v", "libwebp",
		"-quality", itoa(quality), "-compression_level", "4", out}
}

// HeicArgs HEIC/HEIF → JPG/PNG（ffmpeg mov 解复用器 + 内置 HEVC 解码器）。
func HeicArgs(in, out, format string) []string {
	if format == "png" {
		return []string{"-i", in, "-frames:v", "1", "-update", "1", out}
	}
	return []string{"-i", in, "-frames:v", "1", "-update", "1", "-q:v", "2", out}
}