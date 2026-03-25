# CompressCord
A target file size video compressor for chat platforms like Discord using HandBrake

# Features
- Actual modern video codec support with AV1, H.265/HEVC, and H.264/AVC encoders
- Accurate file sizes when using two pass CPU video encoding
- Support for Nvidia NVENC and AMD VCE hardware accelerated video encoding 
- Quality audio using the Opus audio codec with optimizations such as conditional audio stream remuxing
- Easy to use drag-drop GUI and seamless setup

# TODO (because this shit isn't vibe coded)
- Polish overall ui design
  - Prevent ui state changes when job is in progress
  - Implement https://github.com/mindlesswhi/fyne-tooltip
  - ~~Implement progress tracking into ui from handbrake-go~~
  - Context menu support?
  - Simple preset based mode?
- Look into seamless handbrakecli distribution methods that respects gpl
  - Auto download at runtime
  - Or binary embed which would require gpl distribution requirements
- Improve handbrake-go
  - ~~Add context support for force stopping jobs~~
