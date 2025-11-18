# Sistem Tarif Parkir

**Parking Fee Calculation System with Branching Logic - Challenge Project Golang Beginner Daytime Class Bootcamp Lumoshive Academy.**

## 📋 Deskripsi

Sistem perhitungan tarif parkir dengan logika bercabang yang menghitung biaya berdasarkan durasi parkir, status member, dan hari libur.

## 🎯 Fitur

- **Tarif Dasar**: Rp5.000 untuk 2 jam pertama
- **Tarif Per Jam**: Rp2.000/jam mulai jam ke-3
- **Diskon Member**:
  - 50% untuk durasi ≤ 5 jam
  - 30% untuk durasi > 5 jam
- **Biaya Hari Libur**: +Rp3.000 (flat)

## 🚀 Cara Menjalankan

```bash
go run .
```

## 📸 Output Program

![Output Program](image.png)

```
Challenge | Studi Kasus Sistem Tarif Parkir

Durasi: 4 jam, Member: false, Hari Libur: false => Biaya Parkir: Rp9000
Durasi: 2 jam, Member: true, Hari Libur: true => Biaya Parkir: Rp5500
```

## 💡 Contoh Penggunaan

**Case 1**: Parkir 4 jam, bukan member, bukan hari libur

- Tarif: Rp5.000 + (2 × Rp2.000) = **Rp9.000**

**Case 2**: Parkir 2 jam, member, hari libur

- Tarif: Rp5.000 × 50% + Rp3.000 = **Rp5.500**

## 🛠️ Teknologi

- Go 1.25.4
