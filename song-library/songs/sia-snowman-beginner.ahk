; Cazy Lyre - Snowman (Sia) - Beginner tutorial melody
; Direct visual key-light extraction, source timing 1.00x.
; C4 to F5 range; no octave folding. Four Ab4 notes approximated as A4.
; Mouse4 start, Mouse5 stop, F12 exit. No Escape binding.
#Requires AutoHotkey v2.0
#SingleInstance Force
SendMode("Event")
SetKeyDelay(-1, 0)
Persistent()

notes := [
    [0, "H"],
    [851, "W"],
    [1268, "E"],
    [1718, "W"],
    [2569, "W"],
    [3437, "H"],
    [3854, "E"],
    [4288, "W"],
    [4721, "W"],
    [5155, "W"],
    [6440, "W"],
    [6874, "W"],
    [7291, "E"],
    [7724, "W"],
    [8575, "W"],
    [8792, "E"],
    [8992, "W"],
    [9860, "E"],
    [10277, "W"],
    [11161, "E"],
    [11578, "Q"],
    [13297, "G"],
    [13730, "E"],
    [14164, "W"],
    [14998, "W"],
    [15449, "W"],
    [16300, "W"],
    [16750, "W"],
    [16950, "Q"],
    [17150, "H"],
    [20587, "H"],
    [21455, "W"],
    [21872, "E"],
    [22306, "W"],
    [22756, "W"],
    [23590, "H"],
    [24007, "E"],
    [24441, "W"],
    [24892, "W"],
    [25325, "W"],
    [26593, "G"],
    [27010, "Q"],
    [27227, "W"],
    [27878, "W"],
    [28095, "E"],
    [28312, "W"],
    [29162, "E"],
    [29596, "W"],
    [30447, "E"],
    [30881, "W"],
    [31732, "E"],
    [32182, "Q"],
    [34318, "E"],
    [35168, "W"],
    [35619, "W"],
    [36053, "W"],
    [36887, "W"],
    [37337, "W"],
    [37538, "Q"],
    [37754, "H"],
    [39890, "E"],
    [40324, "Q"],
    [40741, "J"],
    [41174, "H"],
    [42042, "D"],
    [42492, "D"],
    [42893, "H"],
    [43327, "J"],
    [43744, "E"],
    [44611, "J"],
    [45045, "Q"],
    [45462, "W"],
    [45896, "Q"],
    [46330, "J"],
    [46747, "H"],
    [47214, "H"],
    [47614, "G"],
    [48048, "J"],
    [48465, "W"],
    [48899, "R"],
    [49766, "W"],
    [50183, "E"],
    [50617, "R"],
    [51051, "E"],
    [51468, "W"],
    [51902, "Q"],
    [52336, "J"],
    [52769, "D"],
    [53186, "H"],
    [53620, "J"],
    [54054, "W"],
    [54488, "E"],
    [54905, "J"],
    [55339, "Q"],
    [55756, "W"],
    [56189, "Q"],
    [56623, "J"],
    [57057, "H"],
    [57507, "H"],
    [57908, "E"],
    [59192, "W"],
    [60494, "R"],
    [61762, "E"],
    [62629, "G"],
    [63080, "G"],
    [63480, "H"],
    [63931, "Q"],
    [64348, "E"],
    [64765, "Q"],
    [65215, "G"],
    [65632, "H"],
    [66066, "J"],
    [66483, "E"],
    [66917, "W"],
    [67768, "Q"],
    [68201, "H"],
    [68635, "Q"],
    [69069, "W"],
    [69486, "E"],
    [69937, "Q"],
    [70354, "G"],
    [70771, "H"],
    [71204, "Q"],
    [71638, "E"],
    [72072, "W"],
    [72923, "Q"],
    [73357, "G"],
    [73790, "H"],
    [74207, "Q"],
    [74641, "E"],
    [75075, "Q"],
    [75492, "G"],
    [75926, "H"],
    [76360, "J"],
    [76777, "E"],
    [77210, "W"],
    [78061, "Q"],
    [78495, "H"],
    [78946, "Q"],
    [79363, "W"],
    [79796, "E"],
    [80230, "Q"],
    [80647, "G"],
    [81081, "H"],
    [81498, "Q"],
    [81932, "E"],
    [82349, "W"],
    [83233, "Q"],
    [83667, "E"],
    [84501, "Q"],
    [85369, "Q"],
    [85802, "W"],
    [86219, "J"],
    [88372, "H"],
    [91375, "F"],
    [93527, "W"],
    [93944, "E"],
    [94811, "Q"],
    [95662, "Q"],
    [96096, "W"],
    [96513, "J"],
    [98231, "W"],
    [98682, "Q"],
    [99099, "H"],
    [102970, "Q"],
    [103186, "W"],
    [103820, "Q"]
]
playing := false
cursor := 1
started := 0
heldKeys := ""
XButton1::StartPlayback()
XButton2::StopPlayback()
F12::ExitApp()
StartPlayback(*) {
    global playing, cursor, started
    StopPlayback()
    cursor := 1
    started := A_TickCount
    playing := true
    SetTimer(PlaybackTick, 5)
}
StopPlayback(*) {
    global playing, heldKeys
    playing := false
    SetTimer(PlaybackTick, 0)
    for , key in StrSplit(heldKeys)
        SendEvent("{" key " up}")
    heldKeys := ""
}
PlaybackTick() {
    global notes, cursor, started, playing, heldKeys
    if (!playing)
        return
    elapsed := A_TickCount - started
    while (playing && cursor <= notes.Length && notes[cursor][1] <= elapsed) {
        heldKeys := notes[cursor][2]
        for , key in StrSplit(heldKeys)
            SendEvent("{" key " down}")
        Sleep(22)
        for , key in StrSplit(heldKeys)
            SendEvent("{" key " up}")
        heldKeys := ""
        cursor += 1
    }
    if (cursor > notes.Length)
        StopPlayback()
}
