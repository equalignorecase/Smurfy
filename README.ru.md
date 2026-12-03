# Smurfy

<p align="center">
  <strong>Переключатель аккаунтов Riot Games</strong> для Windows<br/>
  VALORANT · League of Legends · Legends of Runeterra · Riot Client
</p>

<p align="center">
  <a href="README.md">English</a> · <a href="README.ru.md">Русский</a>
</p>

<p align="center">
  <a href="https://github.com/equalignorecase/Smurfy"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-equalignorecase%2FSmurfy-FF4655?logo=github&logoColor=white" /></a>
  <a href="https://github.com/equalignorecase/Smurfy/releases"><img alt="Releases" src="https://img.shields.io/badge/Download-Releases-2ea44f?logo=github&logoColor=white" /></a>
  <img alt="Platform" src="https://img.shields.io/badge/Windows-10%2F11-0078D4?logo=windows&logoColor=white" />
  <img alt="Stack" src="https://img.shields.io/badge/Wails_v3-Go_%2B_Svelte-red" />
  <img alt="License" src="https://img.shields.io/badge/License-GPL--3.0-blue" />
</p>

**Меняйте аккаунты Riot за пару кликов** — без ввода паролей в Smurfy и без лишних платформ. Сохраните активную сессию Riot Client, восстановите её позже и снова зайдите в VALORANT или League без повторного ввода учётных данных.

---

## Содержание

- [Зачем Smurfy?](#зачем-smurfy)
- [Возможности](#возможности)
- [Как это работает](#как-это-работает)
- [Установка](#установка)
- [Использование](#использование)
- [Командная строка](#командная-строка)
- [Сборка из исходников](#сборка-из-исходников)
- [Данные и настройки](#данные-и-настройки)
- [Отказ от ответственности и безопасность](#отказ-от-ответственности-и-безопасность)
- [Участие в разработке](#участие-в-разработке)
- [Благодарности](#благодарности)
- [Лицензия](#лицензия)

---

## Зачем Smurfy?

Riot Client хранит **одну** активную сессию. Если вы пользуетесь несколькими аккаунтами, аккаунтом для коучинга или общим ПК, обычно приходится выходить и снова вводить пароль.

Smurfy копирует файлы сессии, которые Riot уже держит на диске, в `%AppData%\V-Shift`, а при выборе аккаунта возвращает нужный набор на место. Учётные данные остаются у вас; приложение лишь перемещает локальные файлы.

| | |
| --- | --- |
| **Пароли** | Smurfy их не запрашивает и не хранит |
| **Модель** | Локальный обмен сессиями (сохранить → восстановить) |
| **Фокус** | Только Riot Games (VALORANT, LoL, LoR, Riot Client) |
| **Стек** | [Wails v3](https://v3.wails.io/) + Go + Svelte |

---

## Возможности

- **Переключение в один клик** — сохраните текущую сессию Riot и мгновенно вернитесь к ней позже
- **Интерфейс под Riot** — сразу список аккаунтов Riot (без домашнего экрана «всех платформ»)
- **Ярлыки игр** — закрепите запуск VALORANT / League / LoR на панели действий
- **Темы и трей** — держите переключатель под рукой, не загромождая рабочий стол
- **CLI-токены** — `r`, `riot` или `riotgames` для ярлыков и скриптов
- **Установка или portable** — инсталлятор (`Smurfy Setup.exe`) либо папка рядом с exe
- **Данные на вашем ПК** — настройки и сохранённые сессии по умолчанию в `%AppData%\V-Shift`

---

## Как это работает

```text
┌─────────────────┐     Save current      ┌──────────────────────┐
│  Riot Client    │ ───────────────────►  │  %AppData%\V-Shift   │
│  (активный вход)│                       │  (снимок сессии)     │
└─────────────────┘                       └──────────────────────┘
         ▲                                          │
         │              Login / переключение        │
         └──────────────────────────────────────────┘
```

1. Войдите в Riot Client под нужным аккаунтом.
2. В Smurfy нажмите **Save current** — приложение снимет снимок файлов сессии Riot.
3. Когда аккаунт снова понадобится, выберите его и **Login** — файлы восстановятся, Riot Client перезапустится.

При обычном переключении ничего не отправляется в сеть. Опциональные сетевые функции (обновления, анонимная статистика, отчёты о сбоях) управляются в настройках; подробнее — [PRIVACY.ru.md](PRIVACY.ru.md).

---

## Установка

### Инсталлятор Setup (рекомендуется)

1. Откройте [Releases](https://github.com/equalignorecase/Smurfy/releases) и скачайте **`Smurfy Setup.exe`**  
   (при локальной упаковке файл обычно появляется как `dist\Smurfy Setup.exe`).
2. Запустите установщик. При необходимости подтянется runtime WebView2.
3. Запустите **Smurfy** из меню «Пуск» или с ярлыка на рабочем столе.

### Portable

1. Соберите или получите `Smurfy.exe` (или скачайте `Smurfy-Portable.zip` из упаковки / Releases).
2. До первого запуска создайте рядом с exe папку данных `V-Shift\`, **либо** включите **Settings → Portable Mode**, **либо** используйте portable zip (папка уже внутри архива).
3. Запустите `Smurfy.exe` — системная установка не нужна.

> **Подсказка:** Инсталлятор удобнее, если нужны пункты в «Пуск», корректное удаление и стандартный путь данных `%AppData%\V-Shift`.

---

## Использование

### Графический интерфейс

1. Запустите Riot Client и войдите в аккаунт, который хотите сохранить.
2. Откройте Smurfy → **Save current**.
3. Позже: выберите аккаунт → **Login**. Riot Client откроется с этой сессией.
4. Повторите для каждого аккаунта на этом ПК.

### На каждый день

- Перед переключением закройте Riot Client (или дайте Smurfy закрыть его корректно), чтобы файлы сессии не были заняты.
- Давайте сохранённым аккаунтам понятные имена — так проще различать альты.
- Используйте ярлыки игр на панели действий, если после смены аккаунта всегда запускаете одну и ту же игру.

---

## Командная строка

Короткие коды платформы для Riot:

```text
Smurfy.exe r
Smurfy.exe riot
Smurfy.exe riotgames
```

Примеры:

```powershell
# Открыть поток Riot
.\Smurfy.exe riot

# Полный список флагов
.\Smurfy.exe --help
```

Стиль аргументов CLI унаследован от исходного проекта; в этом форке поддерживаемая поверхность — Riot.

---

## Сборка из исходников

### Требования

| Инструмент | Примечание |
| --- | --- |
| [Go](https://go.dev/dl/) | См. `go.mod` (сейчас Go 1.26.x) |
| [Node.js](https://nodejs.org/) 20+ | Фронтенд |
| [pnpm](https://pnpm.io/) | `pnpm -C frontend install` |
| [Wails v3 CLI](https://v3.wails.io/) | `wails3` |
| [Task](https://taskfile.dev/) | `task` / `wails3 task` |
| [NSIS](https://nsis.sourceforge.io/) | Только для Setup-инсталлятора Windows |

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

### Разработка

```powershell
pnpm -C frontend install
wails3 task dev
# или
task dev
```

### Продакшен-бинарник

```powershell
task build
# → bin\Smurfy.exe
```

### Пакет Setup для Windows

```powershell
task package
# → dist\Smurfy Setup.exe
```

Ручной NSIS (после `task build`):

```powershell
mkdir dist -Force
makensis "-DARG_WAILS_AMD64_BINARY=$PWD\bin\Smurfy.exe" build\windows\nsis\project.nsi
# → dist\Smurfy Setup.exe
```

Метаданные продукта:

- `build/config.yml` — `productName: Smurfy`, `productIdentifier: com.equalignorecase.smurfy`
- `build/windows/info.json` — ресурсы версии Windows


---

## Данные и настройки

| Что | Где / примечание |
| --- | --- |
| Данные приложения (по умолчанию) | `%AppData%\V-Shift` |
| Настройки | `V-Shift.settings.json` (в папке данных) |
| Идентификатор продукта | `com.equalignorecase.smurfy` |
| Пароли | **Не хранятся** — только файлы сессии Riot Client и локальный ID-маркер |
| Portable | Рядом с `Smurfy.exe` при portable-раскладке |

Подробнее о сети, логах и опциональной статистике: [PRIVACY.ru.md](PRIVACY.ru.md) · [PRIVACY.md](PRIVACY.md)

---

## Отказ от ответственности и безопасность

Smurfy — это **удобный инструмент для аккаунтов**. Это не чит-клиент, не инжектор, не бустер ранга и не программа, которая меняет память игры или сетевой трафик ради преимущества.

- Используйте ПО в соответствии с [условиями Riot](https://www.riotgames.com/en/terms-of-service).
- Вы сами несёте ответственность за использование программы на своих аккаунтах и устройствах.
- Товарные знаки (Riot, VALORANT, League of Legends и др.) принадлежат владельцам; проект **не** связан с Riot Games и не одобрен ими.

Полный текст: [DISCLAIMER.ru.md](DISCLAIMER.ru.md) · [DISCLAIMER.md](DISCLAIMER.md)  
Сторонние уведомления: [OPEN_SOURCE_LICENSES.txt](OPEN_SOURCE_LICENSES.txt)

---

## Участие в разработке

Баг-репорты, идеи и pull request’ы приветствуются.

- Issues: [GitHub Issues](https://github.com/equalignorecase/Smurfy/issues)

Держите изменения сфокусированными, ясно описывайте проблему и следуйте стилю проекта.

---

## Благодарности

- **[Nanda070](https://github.com/Nanda070)** — V-Shift ([Nanda070/V-Shift](https://github.com/Nanda070/V-Shift))

---

## Лицензия

Распространяется на условиях [GNU General Public License v3.0](LICENSE).  
Также см. [OPEN_SOURCE_LICENSES.txt](OPEN_SOURCE_LICENSES.txt) для уведомлений о зависимостях.

---

<p align="center">
  <a href="README.md">← Read in English</a>
</p>
