# İzole macOS test düzeni

Windows'taki Claude Code, macOS VM'de testleri çalıştırır. VM'den dışarıya yalnız düz metin rapor çıkar.

## Nasıl kapalı

- **Ağ:** VM'in ağ kartı `restrict=on`. Misafir internete, yerel ağa ve Windows'un `127.0.0.1` servislerine ulaşamaz. DNS de kapalı.
- **Tek kapı:** `127.0.0.1` üzerinde SSH port yönlendirmesi. Bağlantıyı yalnız Windows açar.
- **Başlatmada denetim:** izolasyon satırı olan VM, QEMU komutu izin listesinden geçmezse hiç başlamaz. Eklentiler ağ kartı, kanal, paylaşım ekleyemez.
- **Guest Tools:** izole VM'de başlamaz. Pano, paylaşımlı klasör, sürükle-bırak kapalı.
- **Koruma:** izole VM klonlanınca klon da izole. İzole VM'e ek NAT kartı eklenemez, ağ modu değiştirilemez.
- **SSH istemcisi:** ajan, X11, port yönlendirme, kaçış tuşu, yerel komut kapalı. Ayrı anahtar, sabitlenmiş host anahtarı.
- **Dosya yönü:** kaynak kod Windows'tan VM'e gider. VM'den dosya gelmez.
- **Rapor:** renk/terminal kodları, görünmez karakterler silinir. Her misafir satırı `| ` ile başlar, işaretler rastgele kodlu. Boyut sınırlı.
- **Her test:** script VM'i yeniden başlatır, `reims-go vm isolation` ile denetler, VM içinden internete ve Windows portlarına bağlanmayı dener. Biri açıksa test çalışmaz.

## Kurulum (bir kez)

1. VM oluştur. Ağ: NAT. SSH portu ayarla (ör. 2222). Sesi ve GPU hızlandırmayı test VM'inde kapatman önerilir.
2. macOS'ta: Sistem Ayarları > Genel > Paylaşım > **Uzaktan Giriş** aç. Yönetici olmayan ayrı kullanıcı aç (ör. `tester`).
3. macOS'ta Xcode Command Line Tools ve Node kur.
4. Windows'ta anahtarı kur (parolayı bir kez sorar):
   ```powershell
   .\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -Setup
   ```
5. Auteur reposuna `sandbox-test.json` koy (örnek: `sandbox-test.example.json`).
6. Hazırlık, internet açıkken, yalnız sen:
   ```powershell
   .\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -Prepare -AllowNetwork
   ```
   VM'e yalnız `package.json` ve kilit dosyaları gider.
7. VM'i kapat. VM ayarları > Gelişmiş > **Ek argümanlar** alanına ekle:
   ```
   -set netdev.net0.restrict=on
   ```
8. Kontrol:
   ```powershell
   C:\path\reims-go-cli.exe vm isolation auteur-test
   ```
   `"isolated": true` görmelisin.
9. VM'in bu halinin anlık görüntüsünü al.
10. Auteur reposundaki `CLAUDE.md` dosyasına bu klasördeki `CLAUDE.md` içeriğini ekle. `.claude/settings.json` için `settings.example.json`.

## Test

```powershell
.\Invoke-SandboxTest.ps1 -VMName auteur-test -Source C:\path\Auteur -ReimsGo C:\path\reims-go-cli.exe -IncludeWorkingTree
```

Rapor: `%LOCALAPPDATA%\reims-sandbox\reports\test-<tarih>.txt`. Çıkış kodu testinkiyle aynı.

Bağımlılık değişince: ek argüman satırını sil, 6. adımı çalıştır, satırı geri ekle.

## Bilinen sınırlar

- QEMU ve GPU hızlandırma Windows'ta çalışır. VM'den kaçış açığı olursa izolasyon aşılır.
- Hazırlıkta VM'in interneti açık ve Windows'un `127.0.0.1` servislerine ulaşabilir. Hazırlık öncesi yerel geliştirme sunucularını kapat. Hazırlıktan sonra anlık görüntü al.
- VM içindeki yoklama, VM'e daha önce kötü kod girdiyse kandırılabilir. Asıl koruma QEMU ayarıdır; yoklama ek kontroldür. Şüphede anlık görüntüye dön.
- Seri port günlüğü VM klasöründe bir dosyaya yazılır. Bu dosyayı okuma.
- `-Setup` parola sorusu Windows'ta denenmedi. Çıkmazsa anahtarı elle ekle: `%LOCALAPPDATA%\reims-sandbox\id_ed25519.pub` içeriği misafirde `~/.ssh/authorized_keys`.
