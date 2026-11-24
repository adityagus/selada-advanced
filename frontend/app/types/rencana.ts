export interface RencanaFilterParams {
  id?: string | number
  start?: number
  length?: number
  search?: string
  status?: string
  sales_user?: string
}

export interface InputRencanaPayload {
  cust?: string
  custlama?: number
  nm?: string
  nama_customer?: string
  hp?: string
  tgl_rencana?: string
  jam_rencana?: string
  status?: string
  hslaktiv?: number
  katcust?: string
  ket?: string
  keterangan_barang?: string
  ket_rencana?: string
  ket_aktivitas?: string
  sumbercust?: string
  id_sumbercust?: number
  id_rencana?: number
  alamat?: string
  rt?: string
  rw?: string
  kelurahan?: string
  kecamatan?: string
  kota?: string
  kd_kota?: string
  aktiv?: number
  soa?: string
  aktifitas?: string
  jenis_aplikasi?: string
  no_sbg?: string
  url_img?: string
  name_img?: string
}

export interface InquiryItem {
  id_rencana: number
  id_customer?: number
  nama: string
  hp: string
  tgl_rencana?: string
  status: string
  nama_hslaktiv?: string
  id_hslaktiv?: number
  keterangan_barang?: string
  ket_rencana?: string
  ket_aktivitas?: string
  id_sumbercust?: number
  nm_sumbercust?: string
  soa?: string
  aktifitas?: string
  jenis_aplikasi?: string
}
