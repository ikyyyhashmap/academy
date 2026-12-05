# Fiber Link Budget & PoE Class Planner

Before a fiber run is ordered you compute its loss budget: connector pairs, splices and the fiber itself
attenuate the signal; if the total exceeds the transceiver's power budget the link will flap or never come
up. On the copper side, a PoE switch must have enough power for every powered device class. Both are
plain arithmetic — but the number of plausible mistakes is large, so engineers script them.

## Task
1. `budget` = TX power minus RX sensitivity (both dBm). For the optics row, `tx` and `rx` are given.
2. `loss` = km * attenuation + connectors * 0.75 dB + splices * 0.3 dB. Attenuation is 0.35 dB/km for `smf` (1310/1550 nm)
   and 3.0 dB/km for `mmf` at 850 nm. Then add `k * 0.1` if the system has k extra margins — ignore; there
   is no such term.
3. `margin` = budget - loss, printed with exactly 2 decimals (round half up).
4. Link verdict: `ok` if margin >= 3.00 dB, `marginal` if 0 <= margin < 3.00, `fail` if margin < 0.
5. PoE: the switch has `psu` watts. Each PD is in an IEEE 802.3af/at class (0..4) with max power drawn at
   the switch: class 0 = 15.4 W, 1 = 4.0 W, 2 = 7.0 W, 3 = 15.4 W, 4 = 30.0 W. Print `poe headroom` =
   psu - sum, with exactly 2 decimals (round half up), and `poe ok` or `poe overload`.

## Input
Line 1: `tx rx km connectors splices fiber` — tx, rx are dBm values with one decimal (e.g. -3.0, -20.0);
0 < km <= 100 with at most 2 decimals; 0 <= connectors, splices <= 20; fiber is `smf` or `mmf`.
Line 2: `psu n` then n integers (class numbers 0..4). 0 < psu <= 2000, 0 <= n <= 48.
All values are given as decimal strings; parse them as exact decimals (no binary floats).

## Output
Six lines: `budget <dB>`, `loss <dB>`, `margin <dB>`, `verdict <v>`, `poe headroom <W>`, `poe <ok|overload>`.
dB and W values printed with exactly 2 decimals, round half up. No trailing spaces.

## Sample
Input:
```text
-3.0 -20.0 12.5 4 2 smf
120 3 3 4 2
```
Output:
```text
budget 17.00
loss 7.98
margin 9.02
verdict ok
poe headroom 93.60
poe ok
```

## Notes
Use integers in hundredths of a unit (km and dB/km are multiplied as hundredths, then rounded half up to hundredths) (or Python `decimal`) so that rounding is exact; binary floats will get
`x.xx5` cases wrong. Round half up on the *already exact* value; e.g. 2.005 -> 2.01. O(1).
