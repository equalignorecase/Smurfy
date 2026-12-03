# Smurfy

**Smurfy** เป็นแอปโอเพนซอร์สสำหรับสลับบัญชี Riot Games บน Windows 10/11 ใช้กับ VALORANT, League of Legends และ Legends of Runeterra ผ่าน Riot Client แอปบันทึกและเรียกคืนเซสชันในเครื่องโดยไม่ขอรหัสผ่าน

## วิธีใช้

ดาวน์โหลดจาก [GitHub Releases](https://github.com/equalignorecase/Smurfy/releases) เมื่อมีรุ่นเผยแพร่ หรือคอมไพล์จากซอร์สตามขั้นตอนด้านล่าง

1. ล็อกอินบัญชีแรกใน **Riot Client** แล้วกด **Save Current** ใน Smurfy
2. หากต้องการเพิ่มบัญชี ให้กด **Add New** ใน Smurfy ล็อกอินบัญชีถัดไปใน Riot Client แล้วกด **Save Current** และตั้งชื่อให้ต่างจากบัญชีแรก
3. เมื่อต้องการสลับบัญชี ให้ปิดเกม เลือกบัญชีใน Smurfy แล้วกด **Login** ถ้า Riot ขอให้ล็อกอินใหม่ ให้เข้าผ่าน Riot Client แล้วบันทึกเซสชันอีกครั้ง

## คอมไพล์จากซอร์ส

ใช้ Go 1.26.5, Node.js 24 และ pnpm 11.0.8 เปิด PowerShell ในโฟลเดอร์โปรเจกต์แล้วรันคำสั่งต่อไปนี้

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-alpha2.117
wails3 task build
```

ไฟล์ที่ได้คือ `bin\Smurfy.exe` หากต้องการเปิดโหมดพัฒนา ให้ใช้ `wails3 task dev`

## ข้อมูลและสัญญาอนุญาต

ไฟล์เซสชันอยู่ใน `%AppData%\V-Shift` ตามค่าเริ่มต้น ควรเก็บไฟล์เหล่านี้เป็นส่วนตัว Smurfy เป็นโปรเจกต์อิสระจาก Riot Games [นโยบายความเป็นส่วนตัว](PRIVACY.md) · [ข้อจำกัดความรับผิด](DISCLAIMER.md)

พัฒนาต่อยอดจาก [V-Shift ของ Nanda070](https://github.com/Nanda070/V-Shift) ภายใต้สัญญาอนุญาต [GPL-3.0](LICENSE) · [README ภาษารัสเซีย](README.ru.md)
