# Dependency Compatibility Record

เอกสารนี้บันทึกรุ่นซอฟต์แวร์ที่ใช้เป็นเป้าหมายสำหรับการพัฒนา AI Chain Testnet Prototype

ข้อมูลอ้างอิง ณ วันที่ 9 ธันวาคม 2026

## 1. Go Toolchain

- Go version: `1.26.0`
- Toolchain: `go1.26.11`
- GitHub Actions ต้องใช้ Go `1.26.11`

## 2. Cosmos SDK

- Target version: `v0.55.2`
- Repository: https://github.com/cosmos/cosmos-sdk
- ตรวจสอบ breaking changes และ upgrade requirements ก่อนนำมาใช้งาน

## 3. CometBFT

- Cosmos SDK v0.55.2 ระบุ dependency CometBFT `v0.40.0`
- Cosmos SDK release notes แนะนำให้ chain ใช้ CometBFT `v0.40.1`
- Target patch version: `v0.40.1`
- Repository: https://github.com/cometbft/cometbft

ต้องตรวจสอบความเข้ากันได้ของ dependency graph ก่อนเพิ่มลง go.mod

## 4. Cosmos EVM

- EVM integration: Deferred
- Candidate release family: `2026.1`
- Cosmos EVM version family: `v0.7.x`

ยังไม่กำหนดรุ่นสำหรับนำเข้าจริง เนื่องจากต้องตรวจสอบ go.mod และ dependency compatibility ของ release ที่เลือกให้ตรงกับ Cosmos SDK และ CometBFT ก่อน

ห้ามเพิ่ม Cosmos EVM ในขั้นตอน Core migration นี้

## 5. Migration Rules

1. Preserve existing Go prototype code.
2. Do not delete or overwrite working prototype files.
3. Add dependencies incrementally.
4. Verify Go compatibility before every dependency change.
5. Run all GitHub Actions checks after each change.
6. Do not proceed when tests fail.
7. Keep EVM integration as a separate later migration stage.

## 6. Current Status

- [x] Go toolchain updated to 1.26.11
- [x] GitHub Actions updated to Go 1.26.11
- [x] GitHub Actions passed after Go update
- [ ] Cosmos SDK integration
- [ ] CometBFT integration
- [ ] Local four-validator testnet
- [ ] EVM integration
- [ ] AI modules

This document records the planned dependency targets. No Cosmos SDK, CometBFT, or Cosmos EVM dependency has been added yet.
