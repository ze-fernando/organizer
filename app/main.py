import asyncio
import logging
from pathlib import Path
from time import monotonic, sleep

from move import (
    PREFIX,
    move_doc,
    move_image,
    move_kdenlive,
    move_music,
    move_others,
    move_pdf,
    move_sheets,
    move_video,
)
from watchdog.events import PatternMatchingEventHandler
from watchdog.observers import Observer

logging.basicConfig(
    filename="erros_projeto.log",
    level=logging.ERROR,
    format="%(asctime)s - %(levelname)s - %(message)s",
    datefmt="%Y-%m-%d %H:%M:%S",
)


def redirect(file: Path) -> None:
    ext = file.suffix.lower().lstrip(".")
    filename = file.name

    match ext:
        case "pdf":
            move_pdf(file, filename)
        case "xls" | "xlsx" | "csv":
            move_sheets(file, filename)
        case "doc" | "docx":
            move_doc(file, filename)
        case "jpg" | "jpeg" | "png" | "webp" | "gif":
            move_image(file, filename)
        case "mp4" | "webm" | "mov":
            move_video(file, filename)
        case "kdenlive":
            move_kdenlive(file, filename)
        case "mp3" | "wav" | "ogg":
            move_music(file, filename)
        case "potx" | "pptx" | "ppt" | "ppsx":
            move_slide(file, filename)
        case _:
            move_others(file, filename)


def wait_download(path: Path, stable_time: int = 3) -> bool:
    last_size = -1
    stable_since: float | None = None

    while True:
        try:
            size = path.stat().st_size
        except FileNotFoundError:
            return False

        if size == last_size and size > 0:
            if stable_since is None:
                stable_since = monotonic()
            elif monotonic() - stable_since >= stable_time:
                return True
        else:
            last_size = size
            stable_since = None

        sleep(1)


async def process_file(file: Path) -> None:
    try:
        exists = await asyncio.to_thread(wait_download, file)

        if exists:
            await asyncio.to_thread(redirect, file)

    except Exception:
        logging.exception("Erro ao processar o arquivo %s", file)


def create_handler(loop: asyncio.AbstractEventLoop):
    def create(event) -> None:
        if not event.is_directory:
            asyncio.run_coroutine_threadsafe(
                process_file(Path(event.src_path)),
                loop,
            )

    return create


async def main() -> None:
    loop = asyncio.get_running_loop()

    manager = PatternMatchingEventHandler(
        patterns=["*"],
        ignore_patterns=["*.part", "*.tmp", "*.crdownload"],
        ignore_directories=True,
        case_sensitive=False,
    )
    manager.on_created = create_handler(loop)

    observer = Observer()
    observer.schedule(manager, f"{PREFIX}/Downloads/", recursive=False)
    observer.start()

    try:
        await asyncio.Event().wait()
    finally:
        observer.stop()
        await asyncio.to_thread(observer.join)


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        pass
