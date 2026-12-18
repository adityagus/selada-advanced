import test from 'node:test'
import assert from 'node:assert/strict'
import {
  SECURITY_TUJUAN_OPTIONS,
  SECURITY_SOA_OPTIONS,
  getSecurityAktifitasOptions,
  isSecurityJabatan,
  isSecurityStopTujuan,
  isSecurityStatusLockedAktif,
  resolveSecurityStatusCustomer,
} from '../app/utils/security.ts'

test('isSecurityJabatan detects security and satpam roles case-insensitively', () => {
  assert.equal(isSecurityJabatan('SECURITY'), true)
  assert.equal(isSecurityJabatan('Satpam Cabang'), true)
  assert.equal(isSecurityJabatan('Sales'), false)
  assert.equal(isSecurityJabatan(''), false)
})

test('Pelunasan stops workflow and locks Status Customer to Aktif', () => {
  assert.equal(isSecurityStopTujuan('Pelunasan'), true)
  assert.equal(isSecurityStatusLockedAktif('Pelunasan'), true)
  assert.equal(resolveSecurityStatusCustomer('Pelunasan', 'Baru'), 'Aktif')
})

test('Perpanjangan Barang (exo) locks Status Customer to Aktif without stopping workflow', () => {
  assert.equal(isSecurityStopTujuan('Perpanjangan Barang (exo)'), false)
  assert.equal(isSecurityStatusLockedAktif('Perpanjangan Barang (exo)'), true)
  assert.equal(resolveSecurityStatusCustomer('Perpanjangan Barang (exo)', 'Baru'), 'Aktif')
})

test('Pengajuan Barang (new/ado/reo) allows Aktif or Baru Status Customer', () => {
  assert.equal(isSecurityStopTujuan('Pengajuan Barang (new/ado/reo)'), false)
  assert.equal(isSecurityStatusLockedAktif('Pengajuan Barang (new/ado/reo)'), false)
  assert.equal(resolveSecurityStatusCustomer('Pengajuan Barang (new/ado/reo)', 'Baru'), 'Baru')
  assert.equal(resolveSecurityStatusCustomer('Pengajuan Barang (new/ado/reo)', 'Aktif'), 'Aktif')
})

test('Security SOA and Aktifitas options match brief', () => {
  assert.deepEqual([...SECURITY_SOA_OPTIONS], ['Marketing', 'Walk in'])
  assert.equal(SECURITY_TUJUAN_OPTIONS.length, 3)
  assert.equal(getSecurityAktifitasOptions('Marketing').length, 7)
  assert.equal(getSecurityAktifitasOptions('Walk in').length, 4)
  assert.ok(getSecurityAktifitasOptions('Marketing').includes('Pick up services'))
  assert.ok(getSecurityAktifitasOptions('Walk in').includes('CRM'))
})
