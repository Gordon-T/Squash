# Squash
A target file size video compressor for chat platforms like Discord using HandBrake

# Features
- Actual modern video codec support with AV1, H.265/HEVC, and H.264/AVC encoders
- Accurate file sizes when using two pass CPU video encoding
- Support for Nvidia NVENC and AMD VCE hardware accelerated video encoding 
- Quality audio using the Opus audio codec with optimizations such as conditional audio stream remuxing
- Easy to use drag-drop GUI and seamless setup

# TODO (because this shit isn't vibe coded)
- Technical Work
 - ABX test lower Opus bitrates
 - Metadata aware argument selection algorithm?
- UI related
  - Settings tab
   - Notification toggle
   - Save/load selected settings
  - Respecting selected output file?
   - squash suffix tag?
     - Maybe optional disable in settings?
  - About tab
  - Input/output label truncation
  - ~~Prevent ui state changes when job is in progress~~
  - Implement https://github.com/mindlesswhi/fyne-tooltip
  - ~~Implement progress tracking into ui from handbrake-go~~
  - Context menu support?
  - Simple preset based mode?
  - Error handling for a bunch of stuff
   - Setup failing
    - Downloading
    - Checksum
    - Unzipping
   - Invalid input file/directory
   - Invalid output directory
- ~~Look into seamless handbrakecli distribution methods that respects gpl~~
  - ~~Auto download at runtime~~
- Improve handbrake-go
  - ~~Add context support for force stopping jobs~~
