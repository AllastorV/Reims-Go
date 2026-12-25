# İzole macOS test düzeni

Windows'taki Claude Code, macOS VM'de testleri çalıştırır. VM'den dışarıya yalnız düz metin rapor çıkar.

## Nasıl kapalı

- **Ağ:** VM'in ağ kartı `restrict=on`. Misafir internete, yerel ağa ve Windows'un `127.0.0.1` servislerine ulaşamaz.
- **Tek kapı:** `127.0.0.1` üzerinde SSH port yönlendirmesi. Bağlantıyı yalnız Windows açar.
- **Guest Tools:** izolasyon satırı olan VM'de hiç başlamaz. Pano, paylaşımlı klasör, sürükle-bırak kapalı.
- **SSH istemcisi:** ajan, X11, port yönlendirme, kaçış tuşu, yerel komut kapalı. Ayrı anahtar, sabitlenmiş host anahtarı.
- **Dosya yönü:** kaynak kod Windows'tan VM'e gider. VM'den dosya gelmez.
- **Rapor:** çıktıdaki renk/terminal kodları ve görünmez karakterler silinir, boyut sınırlanır.
- **İki kontrol:** `reims-go vm isolation` QEMU komutunu denetler. Script testten önce VM içinden internete ve Windows portlarına bağlanmayı dener; biri açıksa test çalışmaz.

## Kurulum (bir kez)

1. VM oluştur. Ağ: NAT. SSH portu ayarla (ör. 2222).
2. macOS'ta: Sistem Ayarları > Genel > Paylaşım > **Uzaktan Giriş** aç. Test için ayrı, yönetici olmayan kullanıcı aç (ör. `tester`).
3. macOS'ta Xcode Command Line Tools ve Node kur. Auteur bağımlılıkları için aşağıdaki hazırlık adımı.
4. Windows'ta anahtarı kur:
   ```powershell
   .\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -Setup
   ```
   `tester` parolasını bir kez sorar.
5. Auteur reposuna `sandbox-test.json` koy (örnek: `sandbox-test.example.json`).
6. Hazırlık (internet açıkken, yalnız sen):
   ```powershell
   .\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -Prepare -AllowNetwork
   ```
7. VM'i kapat. VM ayarları > Gelişmiş > **Ek argümanlar** alanına ekle:
   ```
   -set netdev.net0.restrict=on
   ```
8. VM'i aç. Kontrol et:
   ```powershell
   C:\path\reims-go-cli.exe vm isolation auteur-test
   ```
   `"isolated": true` görmelisin.
9. Auteur reposundaki `CLAUDE.md` dosyasına bu klasördeki `CLAUDE.md` içeriğini ekle. `.claude/settings.json` için `settings.example.json`.

## Test

```powershell
.\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -IncludeWorkingTree
```

Rapor: `%LOCALAPPDATA%\reims-sandbox\reports\test-<tarih>.txt`. Çıkış kodu testinkiyle aynı.

Bağımlılık değişince 6. adım: ek argüman satırını sil, hazırlığı çalıştır, satırı geri ekle.

## Bilinen sınırlar

- QEMU ve GPU hızlandırma Windows'ta çalışır. VM'den kaçış açığı olursa izolasyon aşılır. En sıkı kurulum için testte GPU'yu kapat.
- Ekran görüntüsü penceresi açık kalır; görüntü host'a gelir ama dosya veya komut gelmez.
- Ses kaydı açıksa misafir mikrofonu duyar. Test VM'inde sesi kapat.
- Hazırlıkta VM'in interneti açıktır; o sırada VM'de yalnız Auteur kaynağı bulunur.
