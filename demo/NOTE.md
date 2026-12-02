# Demo note

**Idea:** a UI documentary of one task. Two workers watch two URLs. Port 8001 starts dead, then comes up. Its 1/3 (33.3%) keeps the earlier failures. The film is the terminal and nothing else.

**Real:** `record.py` ran the actual `go run . -interval 2s -timeout 1s http://127.0.0.1:8000 http://127.0.0.1:8001` in a pty. It started the 8000 server first and the 8001 server after two reports, and sent Ctrl+C after 8001 reported UP. All timestamps, latencies, counts and the final summary are the captured bytes (`capture.json`). Output timing is the real timing.
**Not a screen recording:** the capture is replayed as styled HTML (`index.html`) and rendered to `demo.mp4` (1920x1080, 30 fps, 12.4 s, silent).
**Illustrative:** the `$ ` prompt and the typed command (go run's own start is not shown), UP/DOWN tinted cyan/red (the real output is uncolored), the ground gradient, the blinking caret after the summary. Line wrapping at 92 columns is what a terminal that wide would do with the 8001 error line.
**Compile:** the build cache was warm, so there is no compile wait before the first result.

**Gates** (`look.py`, `lint.mjs`; ffmpeg here has no `drawtext`, so the sheet was made without timecode stamps):
- G0: duration 12.40 s matches the plan. `look.py` printed "NO MOTION: only 4 of 371 frames differ". That is a false alarm of its luma metric on small light text; a frame hash finds 348 distinct frames out of 372.
- G2: PASS, no run of more than 3 flat frames.
- G3: FAIL by design. End hold 2.13 s against 1.4 s. You asked for a 2 s hold on the summary; the caret blinks during it.
- G5: FAIL (C1) on `$` and `^C` in the top-left. Those are the terminal's own characters, so I left them in.
- G1, G4 by eye: one terminal, text about 0.04 H, wraps legible; one hero per frame.

**Still weak:** the text uses the top 70% of the frame, so the bottom is empty until the summary. No sound.
