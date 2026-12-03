# Squash

<p align="center">
 A video compressor that aims to make it easy to compress higher quality video for chat platforms like Discord 
  <br>
</p>
<p align="center">
<img src="/images/UI.png" />
</p>

# Features
- Modern video codec support with AV1, H.265/HEVC, VP9 on top of H.264/AVC for legacy compatibility
- More accurate file sizes by using two pass video encoding
- Support for Nvidia NVENC, AMD VCE, and Intel QuickSync hardware accelerated video encoding 
- Quality audio using the Opus audio codec with optimizations such as conditional audio stream remuxing
- Easy to use drag-drop GUI and automated setup included

# Usage
> [!warning]
> Only Windows is properly supported at this time. Other platforms such as MacOS and most Linux Distros will build and run but not actually work.
1. Run Squash
2. Drag and drop your video file anywhere in the app

### Optional
- Have HandBrakeCLI installed within your system environment / PATH beforehand otherwise Squash will prompt you to automatically download a portable copy to use
- Configure whatever video codec and settings you want and save it so future usage will be even more seamless

# Building
## Prerequisites 
- Go >= `1.26.2`
- [Fyne](https://docs.fyne.io/started/quick/) >= `2.7.2`