# Go File Organizer

A simple Go CLI app that organizes files into folders based on file extension.

## What It Does

If a folder contains files like:

- `report.docx`
- `notes.pdf`
- `image.png`

The app will move them into folders like:

- `docx/report.docx`
- `pdf/notes.pdf`
- `png/image.png`

## Requirements

- Go installed

## Run The App

From the project root, run:

```powershell
go run .\cmd\file-organizer -source "C:\path\to\your\folder"
```

Example:

```powershell
go run .\cmd\file-organizer -source "C:\Users\PC\Desktop\Irfan stuffs"
```

## Notes

- Use quotes if the folder path contains spaces.
- Files are moved, not copied.
- Files without an extension are ignored.
