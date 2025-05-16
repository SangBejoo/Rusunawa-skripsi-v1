-- phpMyAdmin SQL Dump
-- version 5.2.1
-- https://www.phpmyadmin.net/
--
-- Host: 127.0.0.1
-- Generation Time: May 06, 2025 at 02:17 PM
-- Server version: 10.4.32-MariaDB
-- PHP Version: 8.2.12

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `peminjamanruangan`
--

-- --------------------------------------------------------

--
-- Table structure for table `fasilitas`
--

CREATE TABLE `fasilitas` (
  `idfasilitas` int(11) NOT NULL,
  `namafasilitas` varchar(255) NOT NULL,
  `keteranganfasilitas` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `laporankerusakan`
--

CREATE TABLE `laporankerusakan` (
  `idlaporankerusakan` int(11) NOT NULL,
  `id` int(11) NOT NULL,
  `judullaporan` varchar(50) NOT NULL,
  `catatanlaporan` text NOT NULL,
  `filebuktilaporan` text NOT NULL,
  `tanggal` date NOT NULL,
  `waktulaporan` datetime NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `notifikasi`
--

CREATE TABLE `notifikasi` (
  `idnotifikasi` int(11) NOT NULL,
  `idpeminjamanruangan` int(11) NOT NULL,
  `id` int(11) NOT NULL,
  `judul` varchar(50) NOT NULL,
  `waktu` datetime NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `peminjamanpembayaran`
--

CREATE TABLE `peminjamanpembayaran` (
  `idpeminjamanpembayaran` int(11) NOT NULL,
  `idpeminjamanruangan` int(11) NOT NULL,
  `atasnama` varchar(25) NOT NULL,
  `norek` varchar(20) NOT NULL,
  `namabank` varchar(20) NOT NULL,
  `buktipembayaran` text NOT NULL,
  `tanggal` date NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `peminjamanruangan`
--

CREATE TABLE `peminjamanruangan` (
  `idpeminjamanruangan` int(11) NOT NULL,
  `id` int(11) NOT NULL,
  `idruang` int(11) NOT NULL,
  `jumlahpeserta` varchar(5) NOT NULL,
  `perihal` text NOT NULL,
  `filelampiran` text NOT NULL,
  `waktumulai` datetime NOT NULL,
  `waktuselesai` datetime NOT NULL,
  `waktupeminjaman` datetime NOT NULL DEFAULT current_timestamp(),
  `status` varchar(255) NOT NULL,
  `catatan` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `peminjamanruanganfasilitas`
--

CREATE TABLE `peminjamanruanganfasilitas` (
  `idpeminjamanruanganfasilitas` int(11) NOT NULL,
  `idpeminjamanruangan` int(11) NOT NULL,
  `namafasilitas` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `pengguna`
--

CREATE TABLE `pengguna` (
  `id` int(11) NOT NULL,
  `nip` varchar(25) NOT NULL,
  `nama` varchar(255) NOT NULL,
  `email` varchar(255) NOT NULL,
  `password` text NOT NULL,
  `telepon` varchar(12) NOT NULL,
  `alamat` text NOT NULL,
  `fotoprofil` varchar(255) NOT NULL,
  `level` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_swedish_ci;

-- --------------------------------------------------------

--
-- Table structure for table `ruang`
--

CREATE TABLE `ruang` (
  `idruang` int(11) NOT NULL,
  `namaruangan` varchar(255) NOT NULL,
  `foto` text NOT NULL,
  `harga` varchar(50) NOT NULL,
  `kapasitas` varchar(5) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- --------------------------------------------------------

--
-- Table structure for table `ruangfoto`
--

CREATE TABLE `ruangfoto` (
  `idruangfoto` int(11) NOT NULL,
  `idruang` int(11) NOT NULL,
  `foto` text NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

--
-- Indexes for dumped tables
--

--
-- Indexes for table `fasilitas`
--
ALTER TABLE `fasilitas`
  ADD PRIMARY KEY (`idfasilitas`);

--
-- Indexes for table `laporankerusakan`
--
ALTER TABLE `laporankerusakan`
  ADD PRIMARY KEY (`idlaporankerusakan`),
  ADD KEY `id` (`id`);

--
-- Indexes for table `notifikasi`
--
ALTER TABLE `notifikasi`
  ADD PRIMARY KEY (`idnotifikasi`),
  ADD KEY `idpeminjamanruangan` (`idpeminjamanruangan`,`id`);

--
-- Indexes for table `peminjamanpembayaran`
--
ALTER TABLE `peminjamanpembayaran`
  ADD PRIMARY KEY (`idpeminjamanpembayaran`),
  ADD KEY `idpeminjamanruangan` (`idpeminjamanruangan`);

--
-- Indexes for table `peminjamanruangan`
--
ALTER TABLE `peminjamanruangan`
  ADD PRIMARY KEY (`idpeminjamanruangan`),
  ADD KEY `id` (`id`,`idruang`),
  ADD KEY `idruang` (`idruang`);

--
-- Indexes for table `peminjamanruanganfasilitas`
--
ALTER TABLE `peminjamanruanganfasilitas`
  ADD PRIMARY KEY (`idpeminjamanruanganfasilitas`),
  ADD KEY `idpeminjamanruangan` (`idpeminjamanruangan`);

--
-- Indexes for table `pengguna`
--
ALTER TABLE `pengguna`
  ADD PRIMARY KEY (`id`);

--
-- Indexes for table `ruang`
--
ALTER TABLE `ruang`
  ADD PRIMARY KEY (`idruang`);

--
-- Indexes for table `ruangfoto`
--
ALTER TABLE `ruangfoto`
  ADD PRIMARY KEY (`idruangfoto`),
  ADD KEY `idruang` (`idruang`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `fasilitas`
--
ALTER TABLE `fasilitas`
  MODIFY `idfasilitas` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `laporankerusakan`
--
ALTER TABLE `laporankerusakan`
  MODIFY `idlaporankerusakan` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `notifikasi`
--
ALTER TABLE `notifikasi`
  MODIFY `idnotifikasi` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `peminjamanpembayaran`
--
ALTER TABLE `peminjamanpembayaran`
  MODIFY `idpeminjamanpembayaran` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `peminjamanruangan`
--
ALTER TABLE `peminjamanruangan`
  MODIFY `idpeminjamanruangan` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `peminjamanruanganfasilitas`
--
ALTER TABLE `peminjamanruanganfasilitas`
  MODIFY `idpeminjamanruanganfasilitas` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `pengguna`
--
ALTER TABLE `pengguna`
  MODIFY `id` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `ruang`
--
ALTER TABLE `ruang`
  MODIFY `idruang` int(11) NOT NULL AUTO_INCREMENT;

--
-- AUTO_INCREMENT for table `ruangfoto`
--
ALTER TABLE `ruangfoto`
  MODIFY `idruangfoto` int(11) NOT NULL AUTO_INCREMENT;

--
-- Constraints for dumped tables
--

--
-- Constraints for table `laporankerusakan`
--
ALTER TABLE `laporankerusakan`
  ADD CONSTRAINT `laporankerusakan_ibfk_1` FOREIGN KEY (`id`) REFERENCES `pengguna` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Constraints for table `notifikasi`
--
ALTER TABLE `notifikasi`
  ADD CONSTRAINT `notifikasi_ibfk_1` FOREIGN KEY (`idpeminjamanruangan`) REFERENCES `peminjamanruangan` (`idpeminjamanruangan`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Constraints for table `peminjamanpembayaran`
--
ALTER TABLE `peminjamanpembayaran`
  ADD CONSTRAINT `peminjamanpembayaran_ibfk_1` FOREIGN KEY (`idpeminjamanruangan`) REFERENCES `peminjamanruangan` (`idpeminjamanruangan`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Constraints for table `peminjamanruangan`
--
ALTER TABLE `peminjamanruangan`
  ADD CONSTRAINT `peminjamanruangan_ibfk_1` FOREIGN KEY (`idruang`) REFERENCES `ruang` (`idruang`),
  ADD CONSTRAINT `peminjamanruangan_ibfk_2` FOREIGN KEY (`id`) REFERENCES `pengguna` (`id`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Constraints for table `peminjamanruanganfasilitas`
--
ALTER TABLE `peminjamanruanganfasilitas`
  ADD CONSTRAINT `peminjamanruanganfasilitas_ibfk_1` FOREIGN KEY (`idpeminjamanruangan`) REFERENCES `peminjamanruangan` (`idpeminjamanruangan`) ON DELETE CASCADE ON UPDATE CASCADE;

--
-- Constraints for table `ruangfoto`
--
ALTER TABLE `ruangfoto`
  ADD CONSTRAINT `ruangfoto_ibfk_1` FOREIGN KEY (`idruang`) REFERENCES `ruang` (`idruang`) ON DELETE CASCADE ON UPDATE CASCADE;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
