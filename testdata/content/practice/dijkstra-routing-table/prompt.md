# Shortest Path Link-State Cost (Dijkstra SPF)

Dalam protokol routing link-state seperti **OSPF (RFC 2328)**, setiap router membangun peta topologi lengkap (**LSDB**) berupa graf berarah berbobot, lalu menjalankan algoritma **Shortest Path First (Dijkstra)** dari dirinya sendiri (`node 0`) ke seluruh router lain.

## Formulasi Matematis
Diberikan graf berarah $G = (V, E)$ dengan $N$ router ($0 \dots N-1$) dan $M$ link berarah $(u, v)$ berbobot positif $w(u, v) \ge 1$. Relaksasi jarak minimum dari router `0` dilakukan dengan:

$$d[v] = \min\big(d[v],\; d[u] + w(u, v)\big)$$

Router yang tidak dapat dijangkau dari router `0` harus menghasilkan **`-1`**.

---

## Format Input
- Baris 1: dua bilangan bulat `N M` ($1 \le N \le 50\,000$, $0 \le M \le 150\,000$).
- `M` baris berikutnya: tiga bilangan bulat `u v w` ($0 \le u, v < N$, $1 \le w \le 10^6$) yang menyatakan link berarah dari `u` ke `v` dengan cost `w`.

## Format Output
Satu baris berisi `N` bilangan bulat yang dipisahkan spasi: jarak minimum dari node `0` ke node `0, 1, ..., N-1` (atau `-1` jika tidak terjangkau).

---

## Contoh 1
**Input:**
```text
4 5
0 1 10
0 2 3
2 1 4
1 3 2
2 3 8
```

**Output:**
```text
0 7 3 9
```

**Penjelasan:**
- `0 -> 0`: `0`
- `0 -> 2`: `3`
- `0 -> 2 -> 1`: `3 + 4 = 7` (lebih murah daripada langsung `0 -> 1` bernilai `10`)
- `0 -> 2 -> 1 -> 3`: `7 + 2 = 9`

## Contoh 2 (Router Terisolasi)
**Input:**
```text
3 1
0 1 5
```

**Output:**
```text
0 5 -1
```

---

## Catatan Kompleksitas
- Gunakan **min-heap / priority queue** agar kompleksitas waktu mencapai $O((N + M) \log N)$.
- **Wajib:** lewati entri heap yang sudah usang (`if d != dist[u]: continue`) agar tidak terjadi *Time Limit Exceeded (TLE)* pada graf padat.
