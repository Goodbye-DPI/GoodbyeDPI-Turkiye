# GoodbyeDPI Türkiye (`0.2.3rc3`) — DNS Yönlendirme ve Paket Bölme Kiti

**GoodbyeDPI Türkiye** (`0.2.3rc3`, Apache-2.0), Türkiye'deki internet servis sağlayıcıları (**Türk Telekom / TTNET**, **Turkcell Superonline**, **TurkNet**, **Vodafone**, **Kablonet**) için özelleştirilmiş `turkey_dnsredir.cmd` yapılandırmalarını ve **Go** tabanlı profil oluşturucu CLI aracını bir araya getirir. Sistem kök sertifikalarına dokunmadan WinDivert sürücüsü üzerinden güvenli DNS yönlendirme ve TLS SNI paket parçalama sağlar.

<img width="1280" height="720" alt="images1" src="https://github.com/user-attachments/assets/80aa4fc4-f317-42a1-9f70-bddb9bec4476" />

## Türkiye İSS Profilleri ve DNS Yönlendirme

- **Türk Telekom & TurkNet Standart Profili**: Varsayılan `-5 --set-ttl 5 --dns-addr 77.88.8.8 --dns-port 1253` parametreleri ile Discord, Roblox ve HTTPS bağlantılarında hızlı ve kararlı çalışma.
- **Superonline & Kablonet Alternatif Modları**: Sıkı DPI uygulayan fiber hatlar için `-5 --set-ttl 3` ve `-9 --set-ttl 5 -e 2 -q` hazır profilleri.
- **Tek Tıkla Kalıcı Hizmet Kurulumu**: Anlık test için `turkey_dnsredir.cmd`, bilgisayar açılışında otomatik çalışması için `service_install_dnsredir_turkey.cmd`, temiz kaldırma için `service_remove.cmd` desteği.
<img width="1280" height="720" alt="images2" src="https://github.com/user-attachments/assets/ad37fecc-37e8-4230-aba3-1159569ae0b0" />

## Go Profil Oluşturucu Kullanımı

**Go 1.22+** ile Türkiye İSS profillerini JSON ve komut satırı parametresi olarak üretin:

```bash
go build -o gdpi-turkiye.exe ./cmd/gdpi-turkiye
./gdpi-turkiye.exe -iss superonline -ttl 3 -dns 77.88.8.8:1253
```
<img width="1280" height="720" alt="images3" src="https://github.com/user-attachments/assets/2448927d-66ad-4708-8257-59e98e05e2f5" />
