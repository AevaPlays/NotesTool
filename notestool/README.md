# Notes Tool

## Overview

The Notes Tool is a command-line utility designed for managing single-line notes organized into collections. It provides a straightforward interface for creating, viewing, adding, and removing notes within specified collections.

## Features

- **Create and Manage Collections:** Automatically creates or opens a collection based on the provided collection name.
- **Display Notes:** Lists all notes currently stored in a selected collection.
- **Add Notes:** Allows users to add new notes to the collection.
- **Remove Notes:** Enables the deletion of specific notes from the collection.
- **Persistent Storage:** Saves notes in a plain text file, encrypting it and ensuring data is retained between sessions.
- **Password protection** Allows users to create password that protects their collection.
- **Interactive Command-Line Interface:** Provides a user-friendly menu-driven approach for managing notes.

## Usage

To use the Notes Tool, follow these steps:

1. **Run the Program:**

    ```bash
    $ ./notestool my collection
    ```

2. **Creating password**
   
    The tool will ask you to create the password. It has to contain at leas 4 symbols.
    If You do not wish to use it just type 0000. Then next time collection can be oppened without it.
   
    ```password
    You are creating new collection my_notes
    Please create a password for it.
    If you do not want use password type 0000.
    12345
    Please repeat the password:
    12345
    ```
4. **Select Operation:**

    You will be presented with a menu to choose from the following operations:

    ```plaintext
    Select operation:
    1. Show notes.
    2. Add a note.
    3. Delete a note.
    4. Exit.
    ```

5. **Display Notes:**

    To view all notes in the collection, select option `1`. The tool will list all notes with their corresponding numbers with time stamps and headings.

    **Example:**
    
    ```plaintext
    Notes:

    001 - 18 Aug 24 21:29 EEST **Coffe** Is my booster
    002 - 18 Aug 24 21:29 EEST Kood/Jõhvi
    003 - 18 Aug 24 21:29 EEST **Team** Project

    Select operation:
    1. Show notes.
    2. Add a note.
    3. Delete a note.
    4. Exit.
    ```

6. **Add a Note:**

    To add a new note, select option `2`. You will be prompted to enter the heading and the text of the note.

    **Example:**
    
    ```plaintext
    Select operation:
    1. Show notes.
    2. Add a note.
    3. Delete a note.
    4. Exit.
    2
    ```
    ```text
    Enter heading of your note:
    README
    Enter the note text:
    The notes tool is a tool that...
    ```

7. **Remove a Note:**

    To delete a note, select option `3`. You will need to enter the number of the note you wish to remove or `0` to cancel.

    **Example:**

    ```plaintext
    You have 4 notes. Enter the number of note to remove or 0 to cancel:
    3
    ```
    If current collection empty you can delete it.

   **Example**

   ```plaintext
   Collection my_notes is empty now.
   If you want to delete empty collection type my_notes or enter anything else to exit.
   my_notes
   ```
   In this case the tool exits

   ```plaintext
   Collection my_notes deleted. Program ends.
   Thank you
   ```

8. **Exit the Tool:**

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

9. **Opening existing collection**

   If you open existing collection the tool will ask password to open it. Exept the case where password was not set.

   ```text
   $ ./notestool my notes
   Please enter password for my_notes:
   pass
   ```

## Data Storage

Each collection is stored in a separate plain text file named after the collection. Each note is saved and encrypted on a new line within this file. The data persists across multiple runs of the tool, allowing you to continue managing your notes without losing any information.

## Thank you
