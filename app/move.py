import shutil
from pathlib import Path

PREFIX = "/home/zeco/"


def move_pdf(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Documentos/pdf/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_slide(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Documentos/slides/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_sheets(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Documentos/sheets/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_doc(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Documentos/Docs/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_image(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Imagens/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_video(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Vídeos/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_music(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Músicas/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_others(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Downloads/others/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)


def move_kdenlive(file: Path, filename: str) -> None:
    dest = Path(PREFIX + "Vídeos/kdenlive/")
    dest.mkdir(parents=True, exist_ok=True)
    shutil.move(file, dest)
