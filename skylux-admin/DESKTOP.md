# Skylux Admin — десктоп (.exe через Tauri)

Приложение в `skylux-admin` обёрнуто в **Tauri 2**: тот же Vue/Vite интерфейс работает в отдельном окне с движком WebView2 на Windows.

## Что нужно на Windows (один раз)

1. **Rust** — https://rustup.rs/  
   После установки: `rustup default stable`

2. **Сборка MSVC** (для компоновки с Windows):  
   установите [Build Tools for Visual Studio](https://visualstudio.microsoft.com/visual-cpp-build-tools/) с рабочей нагрузкой **«Разработка классических приложений на C++»** (или полноценный Visual Studio с этим компонентом).

3. **WebView2** — на Windows 10/11 обычно уже есть. Если окно пустое, поставьте [Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/).

4. **API бэкенда** — десктоп ходит на бэкенд по сети (см. `.env.tauri`). Запускайте ваш Go‑сервер (например на `http://127.0.0.1:8080`) перед логином в приложении.

## Команды (из папки `skylux-admin`)

| Команда | Назначение |
|--------|------------|
| `npm install` | зависимости Node |
| `npm run tauri:dev` | окно приложения + горячая перезагрузка (Vite проксирует `/api` и `/files` на `localhost:8080`) |
| `npm run tauri:build` | production: фронт собирается режимом **`--mode tauri`**, затем Rust собирает установщик/.exe |

Готовый билд: **`src-tauri/target/release/bundle/`** (подкаталог `nsis` или `msi` — установщик; рядом может быть `.exe` приложения).

## URL API в упакованной сборке

В режиме `tauri` загружается **`.env.tauri`**: по умолчанию `VITE_API_BASE_URL=http://127.0.0.1:8080/api/v1`.  

Поменяйте хост/порт перед `npm run tauri:build`, если бэкенд слушает по-другому или на другой машине (тогда укажите полный URL того сервера).

Обычная веб‑сборка **`npm run build`** по‑прежнему использует ваш `.env` (часто `/api/v1` за reverse proxy).

## Иконка приложения

Файл‑основа для иконок: `icon-source.png` (в корне `skylux-admin`). Чтобы пересобрать набор:

```bash
npx tauri icon icon-source.png
```

## Если `tauri build` падает

- ** linker / `link.exe` ** — не установлены C++ Build Tools.  
- **Rust too old** — `rustup update`.  
- **Долго качает зависимости** — первый билд может занять 10–20+ минут.

Я не могу установить MSVC/Rust за вас через эту среду без ваших действий локально — выше минимальный чек‑лист.
