# duplicateFilesHandler

A command-line tool that finds duplicate files in a directory tree and deletes
the copies you pick.

This is my solution to the "Duplicate File Handler" project from the
[Hyperskill](https://hyperskill.org/) Go track. It is a learning exercise
rather than a maintained tool.

## How it works

1. Walks the directory tree and groups files by size, with an optional filter
   on the file extension.
2. Prints the size groups that hold more than one file, sorted by size.
3. On request, hashes the files inside each size group with MD5 and prints the
   groups whose contents match, numbered.
4. On request, deletes the numbers you enter and reports how much space that
   freed.

Grouping by size first means a hash is computed only for files that could
possibly be duplicates, so most of the tree is never read.

## Usage

```
go run . <directory>
```

The tool then asks for a file extension (an empty answer means every file), a
sort order, and whether to look for duplicates and delete them.

Deletion is immediate and permanent. There is no confirmation step and no
recycle bin.
