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


def organize(path: str = "Downloads/") -> None:
    absolute_path = Path(PREFIX + path)

    if not absolute_path.exists():
        return

    files = [f for f in absolute_path.iterdir() if f.is_file()]
    for file in files:
        if wait_download(file):
            redirect(file)


def redirect(file: Path) -> None:
    ext = str(file).split(".")[-1]
    filename = str(file).split("/")[-1]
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
        case _:
            move_others(file, filename)


def wait_download(path: Path, stable_time: int = 3) -> bool:
    last_size: int = -1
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


def create(event) -> None:
    try:
        organize()
    except Exception as e:
        logging.error(f"Erro ao processar o arquivo. Detalhe: {e!s}", exc_info=True)


if __name__ == "__main__":
    manager = PatternMatchingEventHandler(
        patterns=["*"],
        ignore_patterns=[".part", ".tmp", ".crdownload"],
        ignore_directories=True,
        case_sensitive=False,
    )

    manager.on_created = create

    observer = Observer()
    observer.schedule(manager, f"{PREFIX}/Downloads/")

    observer.start()

    try:
        while True:
            sleep(1)
    except KeyboardInterrupt:
        observer.stop()

    observer.join()
