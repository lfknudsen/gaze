# Gaze

List all video files in the current directory, displaying their resolution,
bit-rate, and frame-rate:

```
    BITRATE  WIDTH  HEIGHT  FPS      SIZE  NAME
  2,094,050  1,280     720   60    1.1 GB  example.mp4
  1,714,198    614   1,080   30    829 MB  example2.flv
```

## Dependencies

Requires `ffprobe` (from the `ffmpeg` suite of tools) installed on your PATH.

## Compile

```
go build
```

## Usage

```
gaze [OPTIONS]

Options:
  -c    run sequentially
  -d    print the ffprobe command that would have been executed and exit
  -a    also print a column that shows if the given video has an audio track
  -h    print this help message and exit
  -s string
        how to sort the output. Options are:
         'na': By name, ascending.
         'nd': By name, descending.
         'fa': By fps, ascending.
         'fd': By fps, descending.
         'ba': By bitrate, ascending.
         'bd': By bitrate, descending.
         'ra': By resolution, ascending.
         'rd': By resolution, descending.
         'wa': By width, ascending.
         'wd': By width, descending.
         'ha': By height, ascending.
         'hd': By height, descending.
         (default "na")
```

## Author

lfknudsen
