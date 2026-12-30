<div dir="rtl">

# MK-Type-Auto

**پیشنهاد کلمه فارسی و تبدیل گفتار به متن، در برنامه‌های ویندوز**

سازنده: **Mohammad Kadkhodaei** — [github.com/mohammadkad](https://github.com/mohammadkad) · نسخه **1.2.1** · [English](#english)

هنگام تایپ فارسی، منوی کوچکی زیر محل تایپ باز می‌شود و ادامه کلمه را پیشنهاد می‌دهد. با یک کلید، کلمه کامل و در همان‌جا درج می‌شود. همچنین می‌توانید صحبت کنید تا گفتار شما به متن تبدیل و تایپ شود.

## تصاویر برنامه

**پیشنهاد کلمه هنگام تایپ (تم ویندوز)**

<img src="screenshots/suggest-light.png" alt="پیشنهاد کلمه هنگام تایپ (تم ویندوز)" width="600">

**تم «شب»**

<img src="screenshots/suggest-dark.png" alt="تم «شب»" width="600">

**تایپ زنده گفتار**

<img src="screenshots/speech.png" alt="تایپ زنده گفتار" width="540">

**منوی آیکن برنامه**

<img src="screenshots/tray-menu.png" alt="منوی آیکن برنامه" width="217">

**پنجره تنظیمات**

<img src="screenshots/settings.png" alt="پنجره تنظیمات" width="700">

## امکانات

- پیشنهاد کلمه از حدود ۲۱۳ هزار کلمه فارسی
- یادگیری کلمات پرکاربرد شما و پیشنهاد کلمه بعدی (اختیاری)
- تبدیل گفتار به متن روی خود رایانه، بدون ارسال صدا به اینترنت
- ۷ تم، از جمله تم «ویندوز» که حالت روشن/تیره و رنگ سیستم را دنبال می‌کند
- تنظیم اندازه منو و تعداد پیشنهادها
- فونت وزیرمتن

## نیازمندی‌ها

- ویندوز ۱۰ یا ۱۱، نسخه ۶۴ بیتی
- صفحه‌کلید فارسی
- برای گفتار به متن: میکروفن، و اینترنت فقط برای دانلود اول مدل

## نصب و اجرا

۱. فایل `MK-Type-Auto.exe` را از بخش **Releases** دانلود کنید.

۲. آن را در پوشه‌ای که اجازه نوشتن دارد قرار دهید (مثلاً `D:\MK-Type-Auto`) و اجرا کنید. نیازی به نصب نیست.

۳. در اولین اجرا پنجره تنظیمات باز می‌شود و برنامه می‌پرسد مدل گفتار دانلود شود یا نه.

۴. آیکن **MK** کنار ساعت ویندوز قرار می‌گیرد. کلیک چپ تنظیمات را باز می‌کند و کلیک راست منوی برنامه را.

> چون فایل امضای دیجیتال ندارد و صفحه‌کلید را زیر نظر دارد، ممکن است SmartScreen یا آنتی‌ویروس هشدار دهد.

## کلیدها

| کلید | کار |
|---|---|
| ↑ و ↓ | انتخاب کلمه |
| Tab | درج کلمه انتخاب‌شده |
| Ctrl+1 تا Ctrl+9 | درج کلمه با شماره |
| Esc | بستن منو یا پایان گفتار |
| Ctrl+Alt+Space | فعال یا غیرفعال کردن پیشنهاد کلمه |
| Ctrl+Alt+V | شروع و پایان ضبط گفتار |

کلید تکمیل و دو شورتکات آخر را می‌توانید در تنظیمات تغییر دهید. با کلیک ماوس روی هر پیشنهاد هم کلمه درج می‌شود.

## گفتار به متن (زنده)

۱. مکان‌نما را جایی بگذارید که می‌خواهید متن تایپ شود.

۲. `Ctrl+Alt+V` را بزنید و صحبت کنید. متن همزمان تایپ می‌شود.

۳. برای پایان، دوباره همان کلید یا `Esc` را بزنید.

محدودیت زمانی وجود ندارد. با گزینه **«تایپ فوری گفتار»** (پیش‌فرض روشن) کلمات بلافاصله تایپ و سپس در صورت نیاز اصلاح می‌شوند. اگر خاموشش کنید، هر جمله پس از قطعی شدن (معمولاً در مکث) تایپ می‌شود. اگر هنگام گفتار کلیک یا تایپ کنید، متن قبلی دیگر اصلاح نمی‌شود.

تایپ زنده به پردازنده دارای AVX2 نیاز دارد. روی پردازنده‌های قدیمی‌تر متن با تأخیر زیاد می‌آید. اگر میکروفن کار نکرد، دسترسی برنامه‌های دسکتاپ به میکروفن را در تنظیمات حریم خصوصی ویندوز روشن کنید.

### مدل گفتار

مدل [TinyASR](https://github.com/dkaraush/tinyasr) تلگرام (حدود ۳۶ مگابایت) یک بار دانلود و در پوشه `models` کنار برنامه ذخیره می‌شود. اگر آن پوشه قابل نوشتن نباشد، در `%LOCALAPPDATA%\MK-Type-Auto\models` قرار می‌گیرد.

اگر دانلود انجام نشد، این دو فایل را دستی دریافت کنید و بدون خارج کردن از حالت فشرده در پوشه `models` بگذارید:

- [fa.tzf.gz](https://raw.githubusercontent.com/dkaraush/tinyasr/8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0/models/fa.tzf.gz)
- [silero_vad.onnx.gz](https://raw.githubusercontent.com/dkaraush/tinyasr/8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0/models/silero_vad.onnx.gz)

## تنظیمات

تم، اندازه منو (۷۰ تا ۲۰۰ درصد)، تعداد پیشنهادها (۳ تا ۹)، کلید تکمیل، شورتکات‌ها، فاصله خودکار بعد از تکمیل، یادگیری، پیشنهاد کلمه بعدی، اجرا همراه ویندوز و پاک کردن کلمات آموخته‌شده.

## فایل تنظیمات

همه تنظیمات و ترجیحات در `MK-Type-Auto.json` کنار فایل اجرایی ذخیره می‌شود و دفعات بعد استفاده می‌شود. کلمات آموخته‌شده (`learned.json`) و کلمات شخصی (`mywords.txt`) هم همان‌جا هستند. اگر آن پوشه قابل نوشتن نباشد، این فایل‌ها در `%APPDATA%\MK-Type-Auto` قرار می‌گیرند. تنظیمات نسخه قبلی خودکار منتقل می‌شود.

بخش مدل‌ها در فایل تنظیمات:

| کلید | معنی |
|---|---|
| `model` | شناسه مدل انتخاب‌شده (`fa` یا `en-fa`) |
| `modelsDir` | پوشه مدل‌ها؛ مسیر نسبی (نسبت به برنامه) یا کامل |
| `models` | فهرست مدل‌ها: `id`، `title`، `type`، `language`، و نام، آدرس، حجم و SHA-256 فایل‌ها |

می‌توانید مدل دیگری از نوع `tinyasr` به فهرست اضافه کنید. پیش از ویرایش دستی، برنامه را ببندید. اگر فایل خراب شود، نسخه‌ای از آن با پسوند `.bad` نگه داشته و تنظیمات پیش‌فرض بارگذاری می‌شود.

## کلمات شخصی

فایلی به نام `mywords.txt` کنار فایل اجرایی بسازید، هر کلمه را در یک خط بنویسید، با کدگذاری UTF-8 ذخیره کنید و برنامه را دوباره اجرا کنید.

## حریم خصوصی

- پیشنهاد کلمه و تبدیل گفتار روی رایانه شما انجام می‌شود.
- برنامه فقط برای دانلود مدل به اینترنت وصل می‌شود.
- فقط کلماتی آموخته و ذخیره می‌شوند که در واژه‌نامه برنامه یا فهرست شخصی شما باشند (همراه با ترتیب تکرار آن‌ها)، در فایل `learned.json`.

## محدودیت‌ها

- بعضی برنامه‌ها محل مکان‌نما را اعلام نمی‌کنند. در آن‌ها منو نزدیک آخرین کلیک یا پایین پنجره باز می‌شود.
- برای کار در برنامه‌هایی که با دسترسی Administrator اجرا شده‌اند، MK-Type-Auto هم باید با همان دسترسی اجرا شود.
- منبع بسامد کلمات زیرنویس فیلم است، پس کلمات محاوره‌ای اولویت دارند.

</div>

---

<a id="english"></a>

# English

**Persian word completion and speech-to-text for Windows applications**

Author: **Mohammad Kadkhodaei** — [github.com/mohammadkad](https://github.com/mohammadkad) · Version **1.2.1**

While you type Persian, a small menu under the cursor suggests completions. Speech typing runs offline with [TinyASR](https://github.com/dkaraush/tinyasr).

## Screenshots

**Suggestions while typing**

<img src="screenshots/suggest-light.png" alt="Suggestions while typing" width="600">

**Dark theme**

<img src="screenshots/suggest-dark.png" alt="Dark theme" width="600">

**Live speech typing**

<img src="screenshots/speech.png" alt="Live speech typing" width="540">

**Tray menu**

<img src="screenshots/tray-menu.png" alt="Tray menu" width="217">

**Settings**

<img src="screenshots/settings.png" alt="Settings" width="700">

## Usage

Run `MK-Type-Auto.exe` (Windows 10/11, 64-bit; no installation). Settings open on first run. Left-click the **MK** tray icon for settings, right-click for the menu.

| Key | Action |
|---|---|
| Up / Down | choose a word |
| Tab | complete it |
| Ctrl+1 to Ctrl+9 | pick by number |
| Esc | close the menu or end dictation |
| Ctrl+Alt+Space | suggestions on/off |
| Ctrl+Alt+V | start/stop live speech typing (no time limit) |

- **Model:** about 36 MB, downloaded once into `models` next to the program (or `%LOCALAPPDATA%\MK-Type-Auto\models`).
- **Settings:** `MK-Type-Auto.json` next to the program holds all preferences, the selected model (`model`), its folder (`modelsDir`) and the model list (`models`). `%APPDATA%\MK-Type-Auto` is used if the folder is read-only.
- **Models:** `fa` (Persian) or `en-fa` (English and Persian), chosen in Settings.
- **Personal words:** `mywords.txt` next to the program, one word per line, UTF-8; restart afterwards.
- **Privacy:** text and audio are processed on your computer. The program connects to the internet only to download the model.

## Build

GitHub Actions builds the exe on every push (Actions tab > run > Artifacts). A tag such as `v1.0.0` also publishes it under Releases.

To build on Linux (needs Go, Git, `gcc-mingw-w64-x86-64`, and Rust 1.91 with `rust-src`):

```bash
sh build-asr.sh
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H=windowsgui" -o MK-Type-Auto.exe .
```

## Credits and license

- Word frequencies: [FrequencyWords](https://github.com/hermitdave/FrequencyWords) (CC BY-SA 4.0); the derived `assets/words.tsv` is shared under the same license
- Lexicon: [hazm](https://github.com/roshan-research/hazm) (MIT)
- Font: [Vazirmatn](https://github.com/rastikerdar/vazirmatn) (SIL OFL, `assets/OFL.txt`)
- Speech engine: TinyASR (GPL-3.0-or-later)

MK-Type-Auto is licensed under **GPL-3.0-or-later** (see `LICENSE`).
