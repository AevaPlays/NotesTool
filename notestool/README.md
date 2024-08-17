# Notes Tool

## Overview

The Notes Tool is a command-line utility designed for managing single-line notes organized into collections. It provides a straightforward interface for creating, viewing, adding, and removing notes within specified collections.

## Features

- **Create and Manage Collections:** Automatically creates or opens a collection based on the provided collection name.
- **Display Notes:** Lists all notes currently stored in a selected collection.
- **Add Notes:** Allows users to add new notes to the collection.
- **Remove Notes:** Enables the deletion of specific notes from the collection.
- **Persistent Storage:** Saves notes in a plain text file, ensuring data is retained between sessions.
- **Interactive Command-Line Interface:** Provides a user-friendly menu-driven approach for managing notes.

## Usage

To use the Notes Tool, follow these steps:

1. **Run the Program:**

    ```bash
    $ ./notestool [COLLECTION_NAME]
    ```

2. **Select Operation:**

    You will be presented with a menu to choose from the following operations:

    ```plaintext
    Select operation:
    1. Show notes.
    2. Add a note.
    3. Delete a note.
    4. Exit.
    ```

3. **Display Notes:**

    To view all notes in the collection, select option `1`. The tool will list all notes with their corresponding numbers.

    **Example:**
    
    ```plaintext
    Notes:
    001 - Coffee is for closers
    002 - Kood/Jõhvi
    ```

4. **Add a Note:**

    To add a new note, select option `2`. You will be prompted to enter the text of the note.

    **Example:**
    
    ```plaintext
    Enter the note text:
    Remember to finish code
    ```

5. **Remove a Note:**

    To delete a note, select option `3`. You will need to enter the number of the note you wish to remove or `0` to cancel.

    **Example:**

    ```plaintext
    Enter the number of note to remove or 0 to cancel:
    3
    ```

6. **Exit the Tool:**

    To exit the program, select option `4`.

    **Example:**

    ```plaintext
    Select operation:
    1. Show notes.
    2. Add a note.
    3. Delete a note.
    4. Exit.
    4
    ```

## Data Storage

Each collection is stored in a separate plain text file named after the collection. Each note is saved on a new line within this file. The data persists across multiple runs of the tool, allowing you to continue managing your notes without losing any information.
